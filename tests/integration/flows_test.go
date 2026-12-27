//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthDanSeed(t *testing.T) {
	admin := superadmin(t)
	assert.Equal(t, "superadmin", admin.User.Role)
	if env["ADMIN_USERNAME"] != "" {
		assert.Equal(t, "superadmin", login(t, "/auth/admin/login", env["ADMIN_USERNAME"], env["ADMIN_PASSWORD"]).User.Role)
	}
	// Admin tidak bisa masuk lewat form login biasa.
	call(t, http.StatusUnauthorized, http.MethodPost, "/auth/login", "",
		map[string]string{"identifier": env["ADMIN_SEED_EMAIL"], "password": env["ADMIN_SEED_PASSWORD"]})

	const invited = "co-admin@test.local"
	call(t, http.StatusCreated, http.MethodPost, "/admin/invitations", admin.Token, map[string]string{"email": invited})
	link := regexp.MustCompile(`/admin/invite#(\S+)`).FindStringSubmatch(mailbox.wait(t, invited, "/admin/invite#"))
	require.Len(t, link, 2)
	accept := map[string]string{"token": link[1], "full_name": "Co Admin", "password": password}
	co := decode[account](t, call(t, http.StatusCreated, http.MethodPost, "/auth/admin/invitations/accept", "", accept))
	assert.Equal(t, "co_admin", co.User.Role)
	assert.Equal(t, invited, co.User.Email)
	call(t, http.StatusGone, http.MethodPost, "/auth/admin/invitations/accept", "", accept) // token hanya sekali pakai

	co = unlockCoAdmin(t, co)
	off := map[string]bool{"is_active": false}
	e := call(t, http.StatusForbidden, http.MethodPatch, "/admin/users/"+admin.User.ID+"/status", co.Token, off)
	assert.Equal(t, "FORBIDDEN", e.code())
	call(t, http.StatusForbidden, http.MethodPatch, "/admin/users/"+admin.User.ID, co.Token, map[string]string{"name": "Diganti"})

	// Space milik admin langsung tayang.
	assert.True(t, listed(t, newSpace(t, co, 0)))

	setActive(t, co.User.ID, false)
	creds := map[string]string{"identifier": invited, "password": coAdminPassword}
	assert.Equal(t, "ACCOUNT_INACTIVE", call(t, http.StatusForbidden, http.MethodPost, "/auth/admin/login", "", creds).code())
	setActive(t, co.User.ID, true)
	call(t, http.StatusOK, http.MethodPost, "/auth/admin/login", "", creds)
}

func TestCustomerNonaktif(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	setActive(t, customer.User.ID, false)
	creds := map[string]string{"identifier": customer.User.Email, "password": password}
	assert.Equal(t, "ACCOUNT_INACTIVE", call(t, http.StatusForbidden, http.MethodPost, "/auth/login", "", creds).code())
	call(t, http.StatusUnauthorized, http.MethodGet, "/bookings/me", customer.Token, nil) // sesi lama dicabut gateway

	// Token yang masih diingat gateway tetap ditolak booking-service.
	status, e, err := send(http.MethodPost, bookingURL+"/api/v1/bookings", customer.Token, bookingBody(s, 10, 11))
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, status)
	assert.Equal(t, "ACCOUNT_INACTIVE", e.code())
}

func TestSpaceownerNonaktif(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	require.True(t, listed(t, s))
	id := confirmedBooking(t, customer, s, 10, 12)

	setActive(t, owner.User.ID, false)
	assert.False(t, listed(t, s), "space harus hilang dari Explore")
	b := findBooking(t, customer, id)
	assert.Equal(t, "CONFIRMED", b.Status)
	assert.False(t, b.SpaceAvailable)
	assert.Equal(t, s.Slug, b.SpaceSlug, "customer masih bisa membuka detail space")
	assert.False(t, get[space](t, "/spaces/"+s.Slug, "").IsAvailable)
	e := call(t, http.StatusForbidden, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 14, 15))
	assert.Equal(t, "SPACE_INACTIVE", e.code())

	setActive(t, owner.User.ID, true)
	assert.True(t, listed(t, s), "space tampil lagi setelah owner diaktifkan")
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 14, 15))
}

func TestLanjutkanPembayaran(t *testing.T) {
	customer := register(t, "RENTER")
	s := newSpace(t, register(t, "PROVIDER"), 0)
	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 11)))
	path := "/bookings/" + b.Booking.ID + "/payment"
	type payment struct {
		PaymentURL string    `json:"payment_url"`
		ExpiresAt  time.Time `json:"expires_at"`
	}
	p := get[payment](t, path, customer.Token)
	assert.Equal(t, b.PaymentURL, p.PaymentURL)
	assert.True(t, p.ExpiresAt.After(time.Now()))
	call(t, http.StatusNotFound, http.MethodGet, path, register(t, "RENTER").Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, path, "", nil)

	bookingSQL(t, `UPDATE bookings SET created_at = now() - interval '1 day' WHERE id = $1`, b.Booking.ID)
	assert.Equal(t, "PAYMENT_CLOSED", call(t, http.StatusConflict, http.MethodGet, path, customer.Token, nil).code(), "batas waktunya lewat")

	paid := confirmedBooking(t, customer, s, 12, 13)
	assert.Equal(t, "PAYMENT_CLOSED", call(t, http.StatusConflict, http.MethodGet, "/bookings/"+paid+"/payment", customer.Token, nil).code())
}

func TestDoubleBooking(t *testing.T) {
	s := newSpace(t, register(t, "PROVIDER"), 0)
	customers := []account{register(t, "RENTER"), register(t, "RENTER")}

	// Diulang di beberapa jam supaya kedua request benar-benar sempat berebut.
	for hour := 9; hour < 20; hour++ {
		var wg sync.WaitGroup
		statuses, codes, errs := make([]int, 2), make([]string, 2), make([]error, 2)
		start := make(chan struct{})
		for i, c := range customers {
			wg.Go(func() {
				<-start
				var e envelope
				statuses[i], e, errs[i] = send(http.MethodPost, gatewayURL+"/api/v1/bookings", c.Token, bookingBody(s, hour, hour+1))
				codes[i] = e.code()
			})
		}
		close(start)
		wg.Wait()
		require.NoError(t, errs[0])
		require.NoError(t, errs[1])
		assert.ElementsMatch(t, []int{http.StatusCreated, http.StatusConflict}, statuses, "jam %d", hour)
		assert.Contains(t, codes, "SLOT_TAKEN")
		settle(t, customers...)
	}
	call(t, http.StatusConflict, http.MethodPost, "/bookings", customers[0].Token, bookingBody(s, 18, 21)) // beririsan sebagian
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customers[0].Token, bookingBody(s, 20, 21))  // menempel, boleh
}

func TestBufferAntarBooking(t *testing.T) {
	s, customer := newSpace(t, register(t, "PROVIDER"), 30), register(t, "RENTER")
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 12, 14))

	slots := get[struct {
		Slots []struct {
			StartTime time.Time `json:"start_time"`
			Available bool      `json:"available"`
		} `json:"slots"`
	}](t, fmt.Sprintf("/spaces/%s/availability?date=%s&duration=1", s.ID, at(9).Format(time.DateOnly)), "").Slots
	free := []int{}
	for _, x := range slots {
		if x.Available {
			free = append(free, x.StartTime.In(at(0).Location()).Hour())
		}
	}
	assert.Equal(t, []int{9, 10, 15, 16, 17, 18, 19, 20}, free)

	// Aturan yang sama ditegakkan saat booking dibuat, bukan hanya di tampilan.
	for _, h := range []int{11, 14} {
		assert.Equal(t, "SLOT_TAKEN", call(t, http.StatusConflict, http.MethodPost, "/bookings", customer.Token, bookingBody(s, h, h+1)).code())
	}
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 15, 16))
}

func TestPembatalanDuaPihak(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 10, 12)
	reason := map[string]string{"reason": "Jadwal berubah"}
	c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, reason))
	assert.Equal(t, "PENDING_OWNER", c.Status)
	call(t, http.StatusConflict, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, reason)

	approve := map[string]string{"action": "approve"}
	call(t, http.StatusForbidden, http.MethodPost, "/cancellations/"+c.ID+"/respond", customer.Token, approve) // bukan gilirannya
	assert.Equal(t, "CONFIRMED", findBooking(t, customer, id).Status)
	call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, approve)
	assert.Equal(t, "CANCELLED", findBooking(t, customer, id).Status)
	call(t, http.StatusConflict, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, approve)
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 12)) // slotnya lepas
}

type notifications struct {
	Cancellations []cancellation `json:"cancellations"`
}

func (n notifications) has(id string) bool {
	return slices.ContainsFunc(n.Cancellations, func(c cancellation) bool { return c.ID == id })
}

func TestPembatalanKeAdminLewatRabbitMQ(t *testing.T) {
	msgs := bindQueue(t, "cancellation.requires_admin")
	expect := func(t *testing.T, c cancellation) {
		t.Helper()
		select {
		case m := <-msgs:
			var e struct {
				ID   string `json:"id"`
				Type string `json:"type"`
				Data struct {
					ID        string `json:"id"`
					BookingID string `json:"booking_id"`
					Reason    string `json:"reason"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(m.Body, &e))
			assert.Equal(t, "cancellation.requires_admin", m.RoutingKey)
			assert.Equal(t, "cancellation.requires_admin", e.Type)
			assert.NotEmpty(t, e.ID)
			assert.Equal(t, c.ID, e.Data.ID)
			assert.Equal(t, c.BookingID, e.Data.BookingID)
			assert.Equal(t, "Jadwal berubah", e.Data.Reason)
		case <-time.After(10 * time.Second):
			require.Fail(t, "event tidak masuk queue RabbitMQ")
		}
	}
	reason := map[string]string{"reason": "Jadwal berubah"}
	admin := superadmin(t)

	t.Run("owner sudah nonaktif saat diajukan", func(t *testing.T) {
		owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
		id := confirmedBooking(t, customer, newSpace(t, owner, 0), 10, 12)
		setActive(t, owner.User.ID, false)
		c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, reason))
		assert.Equal(t, "PENDING_ADMIN", c.Status)
		expect(t, c)
		mailbox.wait(t, env["ADMIN_SEED_EMAIL"], "Jadwal berubah")
		assert.True(t, get[notifications](t, "/admin/notifications", admin.Token).has(c.ID))

		call(t, http.StatusForbidden, http.MethodGet, "/admin/notifications", customer.Token, nil)
		call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", admin.Token, map[string]string{"action": "approve"})
		assert.Equal(t, "CANCELLED", findBooking(t, customer, id).Status)
		assert.False(t, get[notifications](t, "/admin/notifications", admin.Token).has(c.ID))
	})
	t.Run("owner dinonaktifkan setelah diajukan", func(t *testing.T) {
		owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
		id := confirmedBooking(t, customer, newSpace(t, owner, 0), 10, 12)
		c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, reason))
		require.Equal(t, "PENDING_OWNER", c.Status)
		setActive(t, owner.User.ID, false)
		assert.Equal(t, "PENDING_ADMIN", findBooking(t, customer, id).Cancellation.Status)
		expect(t, c)
	})
}

type analytics struct {
	TotalViews           int64 `json:"total_views"`
	TotalBookings        int64 `json:"total_bookings"`
	ActiveBookings       int64 `json:"active_bookings"`
	PendingCancellations int64 `json:"pending_cancellations"`
}

type totals struct {
	Currency      string `json:"currency"`
	TotalRevenue  int64  `json:"total_revenue"`
	PendingPayout int64  `json:"pending_payout"`
	TotalRefunded int64  `json:"total_refunded"`
}

func (f finance) total(currency string) totals {
	for _, x := range f.Totals {
		if x.Currency == currency {
			return x
		}
	}
	return totals{}
}

type finance struct {
	Totals       []totals `json:"totals"`
	Transactions []struct {
		BookingID    string `json:"booking_id"`
		Amount       int64  `json:"amount"`
		PayoutStatus string `json:"payout_status"`
	} `json:"transactions"`
	KYCVerified bool `json:"kyc_verified"`
}

func TestAnalyticsDanFinance(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	assert.Equal(t, analytics{}, get[analytics](t, "/owner/analytics", owner.Token))

	for _, viewer := range []string{"", "", customer.Token, owner.Token} { // kunjungan owner sendiri tidak dihitung
		call(t, http.StatusOK, http.MethodPost, "/spaces/"+s.Slug+"/views", viewer, nil)
	}
	first := confirmedBooking(t, customer, s, 10, 12)
	assert.False(t, get[finance](t, "/owner/finance", owner.Token).KYCVerified)
	second := confirmedBooking(t, customer, s, 13, 16)
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 18, 19)) // belum dibayar, tidak dihitung

	assert.Equal(t, analytics{TotalViews: 3, TotalBookings: 2, ActiveBookings: 2}, get[analytics](t, "/owner/analytics", owner.Token))
	f := get[finance](t, "/owner/finance", owner.Token)
	assert.Equal(t, share(5), f.total("IDR").TotalRevenue)
	assert.Equal(t, f.total("IDR").TotalRevenue, f.total("IDR").PendingPayout, "sesi belum selesai, jadi masih ditahan")
	assert.Zero(t, f.total("IDR").TotalRefunded)
	require.Len(t, f.Transactions, 2)
	var sum int64
	for _, x := range f.Transactions {
		sum += x.Amount
		assert.Contains(t, []string{first, second}, x.BookingID)
	}
	assert.Equal(t, f.total("IDR").TotalRevenue, sum)

	// Refund mengurangi pendapatan.
	c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+first+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
	assert.Equal(t, int64(1), get[analytics](t, "/owner/analytics", owner.Token).PendingCancellations)
	call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, map[string]string{"action": "approve"})
	f = get[finance](t, "/owner/finance", owner.Token)
	assert.Equal(t, share(3), f.total("IDR").TotalRevenue)
	assert.Equal(t, refund(2), f.total("IDR").TotalRefunded)
	assert.Equal(t, int64(1), get[analytics](t, "/owner/analytics", owner.Token).TotalBookings)

	assert.Zero(t, get[finance](t, "/owner/finance", register(t, "PROVIDER").Token).total("IDR").TotalRevenue, "owner lain tidak melihat angka ini")
	call(t, http.StatusForbidden, http.MethodGet, "/owner/finance", customer.Token, nil)
}

func TestWebhookTanpaSignature(t *testing.T) {
	status, e, err := send(http.MethodPost, bookingURL+"/internal/webhooks/payment", "", map[string]string{"status": "PAID"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Equal(t, "INVALID_SIGNATURE", e.code())
}

func TestFilterDanUrutanSpace(t *testing.T) {
	owner := register(t, "PROVIDER")
	const city = "Kota Uji Filter"
	add := func(title string, price, capacity, minHours int, city string) string {
		return newSpace(t, owner, 0, map[string]any{"title": title, "price_per_hour": price, "max_capacity": capacity,
			"min_duration_hours": minHours, "location_city": city}).ID
	}
	small := add("Bilik Murah", 80_000, 4, 1, city)
	large := add("Aula Mahal", 900_000, 200, 3, city)
	mid := add("Studio Tengah", 250_000, 20, 2, "kota uji filter") // beda huruf besar-kecil, kota yang sama
	elsewhere := add("Bilik Murah Lain", 80_000, 4, 1, "Kota Uji Lain")

	search := func(query string) []string {
		ids := []string{}
		for _, s := range get[[]space](t, "/spaces?city="+url.QueryEscape(city)+query, "") {
			ids = append(ids, s.ID)
		}
		return ids
	}
	assert.Equal(t, []string{mid, large, small}, search(""), "default: terbaru dulu, kota lain tidak ikut")
	assert.Equal(t, []string{small, mid, large}, search("&sort=price_asc"))
	assert.Equal(t, []string{large, mid, small}, search("&sort=price_desc"))
	assert.Equal(t, []string{small, mid, large}, search("&sort=capacity_asc"))
	assert.Equal(t, []string{large, mid, small}, search("&sort=capacity_desc"))

	assert.Equal(t, []string{mid, large}, search("&min_price=250000&sort=price_asc"), "batas harga ikut dihitung")
	assert.Equal(t, []string{small, mid}, search("&max_price=250000&sort=price_asc"))
	assert.Equal(t, []string{mid}, search("&min_price=100000&max_price=500000"))
	assert.Empty(t, search("&min_price=500000&max_price=100000"))
	assert.Equal(t, []string{small, mid}, search("&min_duration=2&sort=price_asc"))
	assert.Equal(t, []string{mid, large}, search("&min_capacity=20&sort=price_asc"))
	assert.Equal(t, []string{small}, search("&q=bilik"))

	assert.Equal(t, "INVALID_QUERY", call(t, http.StatusBadRequest, http.MethodGet, "/spaces?sort=acak", "", nil).code())

	cities := cityNames(t)
	assert.Contains(t, cities, city)
	assert.NotContains(t, cities, "kota uji filter")
	require.True(t, slices.IsSortedFunc(cities, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }))

	call(t, http.StatusOK, http.MethodPatch, "/admin/spaces/"+elsewhere, superadmin(t).Token, map[string]any{"is_active": false, "reason": "Uji filter kota"})
	assert.NotContains(t, cityNames(t), "Kota Uji Lain", "kota tanpa space tayang tidak ditawarkan")
}

// cityNames berisi kota di Indonesia, karena test berjalan dari localhost.
func cityNames(t *testing.T) (names []string) {
	t.Helper()
	for _, c := range get[[]struct{ Name, Country string }](t, "/cities", "") {
		assert.Equal(t, "ID", c.Country)
		names = append(names, c.Name)
	}
	return names
}

// Pendapatan tetap milik owner saat booking dibuat, walaupun space-nya kemudian pindah tangan.
func TestKeuanganMengikutiPemilikSaatBooking(t *testing.T) {
	seller, buyer, customer := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, seller, 0)
	confirmedBooking(t, customer, s, 10, 12)
	before := get[finance](t, "/owner/finance", seller.Token).Totals
	require.NotEmpty(t, before)

	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), `UPDATE spaces SET provider_id = $2 WHERE id = $1`, s.ID, buyer.User.ID)
	require.NoError(t, err)

	assert.Equal(t, before, get[finance](t, "/owner/finance", seller.Token).Totals)
	assert.Empty(t, get[finance](t, "/owner/finance", buyer.Token).Transactions)
}
