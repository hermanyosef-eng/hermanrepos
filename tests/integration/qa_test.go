//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// book mengirim booking dengan Idempotency-Key. Tidak menghentikan test, jadi aman dipanggil dari goroutine.
func book(token, key string, body map[string]string) (status int, code, id, url string, err error) {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1/bookings", bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Idempotency-Key", key)
	req.Header.Set("X-PIN-Token", pinFor(token))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()
	var e envelope
	if err = json.NewDecoder(res.Body).Decode(&e); err != nil {
		return
	}
	var out created
	_ = json.Unmarshal(e.Data, &out)
	return res.StatusCode, e.code(), out.Booking.ID, out.PaymentURL, nil
}

func TestBookingDikirimUlang(t *testing.T) {
	customer, other := register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, register(t, "PROVIDER"), 0)
	const key = "kunci-uji-0123456789"

	// Klik ganda: dua permintaan bersamaan dengan kunci yang sama hanya membuat satu booking.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			status, code, _, _, err := book(customer.Token, key, bookingBody(s, 10, 11))
			assert.NoError(t, err)
			assert.True(t, status == 201 || code == "BOOKING_IN_PROGRESS", "%d %s", status, code)
		})
	}
	wg.Wait()
	assert.Len(t, get[[]changeable](t, "/bookings/me", customer.Token), 1)
	_, _, first, url, err := book(customer.Token, key, bookingBody(s, 10, 11))
	require.NoError(t, err)
	_, _, again, sameURL, err := book(customer.Token, key, bookingBody(s, 10, 11))
	require.NoError(t, err)
	assert.Equal(t, []string{first, url}, []string{again, sameURL})
	assert.NotEmpty(t, url)

	_, code, _, _, _ := book(customer.Token, key, bookingBody(s, 12, 13))
	assert.Equal(t, "IDEMPOTENCY_CONFLICT", code, "jadwal lain")
	_, code, _, _, _ = book(other.Token, key, bookingBody(s, 10, 11))
	assert.Equal(t, "SLOT_TAKEN", code, "kunci hanya berlaku untuk pemiliknya")
	status, _, _, _, _ := book(customer.Token, "pendek", bookingBody(s, 12, 13))
	assert.Equal(t, http.StatusBadRequest, status)
}

func TestBatasBookingBelumDibayar(t *testing.T) {
	customer := register(t, "RENTER")
	s := newSpace(t, register(t, "PROVIDER"), 0)
	confirmedBooking(t, customer, s, 9, 10) // Yang sudah dibayar tidak dihitung.

	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[string]int{}
	for i := range 6 {
		wg.Go(func() {
			_, e, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings", customer.Token, bookingBody(s, 11+i, 12+i))
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			codes[e.code()]++
		})
	}
	wg.Wait()
	assert.Equal(t, map[string]int{"": 3, "TOO_MANY_UNPAID": 3}, codes)

	bookingSQL(t, `UPDATE bookings SET created_at = now() - interval '1 day' WHERE renter_id = $1 AND status = 'PENDING_PAYMENT'`, customer.User.ID)
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 18, 19)) // Batas waktu yang lama sudah lewat.
}

func TestRescheduleSaatSpaceDijeda(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 10, 12)
	pause := func(on bool) {
		call(t, http.StatusOK, http.MethodPut, "/provider/spaces/"+s.ID+"/pause", owner.Token, map[string]bool{"is_paused": on})
	}
	pause(true)
	assert.True(t, mine(t, customer, id).CanReschedule)
	day := at(14).Format("2006-01-02")
	call(t, http.StatusForbidden, http.MethodGet, "/spaces/"+s.ID+"/availability?date="+day, "", nil)
	call(t, http.StatusOK, http.MethodGet, "/spaces/"+s.ID+"/availability?date="+day+"&duration=2&except_booking="+id, customer.Token, nil)
	call(t, http.StatusForbidden, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 18, 19))
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+id+"/reschedule", customer.Token, moveTo(14))

	// Diturunkan admin: tidak bisa dipindah.
	second := newSpace(t, owner, 0)
	id = confirmedBooking(t, customer, second, 10, 12)
	call(t, http.StatusOK, http.MethodPatch, "/admin/spaces/"+second.ID, superadmin(t).Token, map[string]any{"is_active": false, "reason": "Fotonya bukan ruang ini"})
	assert.False(t, mine(t, customer, id).CanReschedule)
	call(t, http.StatusNotFound, http.MethodPost, "/bookings/"+id+"/reschedule", customer.Token, moveTo(14))
}

func TestAlasanPenolakanPembatalan(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 10, 12)
	c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
	path := "/cancellations/" + c.ID + "/respond"
	call(t, http.StatusUnprocessableEntity, http.MethodPost, path, owner.Token, map[string]string{"action": "reject"})
	const reason = "Studio sudah disiapkan khusus"
	call(t, http.StatusOK, http.MethodPost, path, owner.Token, map[string]string{"action": "reject", "reason": reason})
	mailbox.wait(t, customer.User.Email, reason)
	type noted struct {
		Cancellation struct {
			Note string `json:"response_note"`
		} `json:"cancellation"`
	}
	assert.Equal(t, reason, get[noted](t, "/bookings/"+id, customer.Token).Cancellation.Note)
}

// Setelah space berpindah tangan, booking lama tetap diurus dan dihitung untuk pemilik lamanya.
func TestPemilikSaatBookingMengurusPembatalan(t *testing.T) {
	seller, buyer, customer := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, seller, 0)
	id := confirmedBooking(t, customer, s, 10, 12)
	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), `UPDATE spaces SET provider_id = $2 WHERE id = $1`, s.ID, buyer.User.ID)
	require.NoError(t, err)

	type stats struct {
		Total int `json:"total_bookings"`
	}
	assert.Equal(t, 1, get[stats](t, "/owner/analytics", seller.Token).Total)
	assert.Zero(t, get[stats](t, "/owner/analytics", buyer.Token).Total)

	c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
	assert.Empty(t, get[[]cancellation](t, "/owner/cancellations", buyer.Token))
	assert.Len(t, get[[]cancellation](t, "/owner/cancellations", seller.Token), 1)
	approve := map[string]string{"action": "approve"}
	call(t, http.StatusNotFound, http.MethodPost, "/cancellations/"+c.ID+"/respond", buyer.Token, approve)
	call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", seller.Token, approve)
}

func TestUsernameSuperadminPermanen(t *testing.T) {
	admin := superadmin(t)
	path := "/admin/users/" + admin.User.ID
	type named struct {
		Username *string `json:"username"`
	}
	name := "penjaga.uji"
	if u := decode[named](t, call(t, http.StatusOK, http.MethodPatch, path, admin.Token, map[string]string{})).Username; u != nil {
		name = *u
	}
	set := func(want int, v string) envelope {
		return call(t, want, http.MethodPatch, path, admin.Token, map[string]string{"username": v})
	}
	set(http.StatusOK, name) // Yang masih kosong boleh diisi sekali; nilai yang sama tidak dihitung perubahan.
	assert.Equal(t, "USERNAME_LOCKED", set(http.StatusForbidden, "nama.lain").code())
	assert.Equal(t, "USERNAME_LOCKED", set(http.StatusForbidden, "").code())
	login(t, "/auth/admin/login", name, env["ADMIN_SEED_PASSWORD"])
}
