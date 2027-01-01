//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type checkinTicket struct {
	Token       string     `json:"checkin_token"`
	BookingID   string     `json:"booking_id"`
	Status      string     `json:"status"`
	Customer    string     `json:"customer_name"`
	Already     bool       `json:"already_checked_in"`
	CheckedInAt *time.Time `json:"checked_in_at"`
}

type review struct {
	ID         string   `json:"id"`
	Rating     int      `json:"rating"`
	Reviewer   string   `json:"reviewer_name"`
	PhotoURLs  []string `json:"photo_urls"`
	OwnerReply *string  `json:"owner_reply"`
}

type reviewPage struct {
	Reviews []review `json:"reviews"`
	Total   int      `json:"total"`
	HasMore bool     `json:"has_more"`
}

type rated struct {
	AvgRating   float64 `json:"avg_rating"`
	ReviewCount int     `json:"review_count"`
}

func bookingSQL(t *testing.T, sql string, args ...any) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), bookingDSN)
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

func TestCheckinQR(t *testing.T) {
	owner, other, customer, stranger := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 9, 11)
	qr := "/bookings/" + id + "/checkin-qr"
	scan := func(want int, who account, token string) envelope {
		return call(t, want, http.MethodPost, "/owner/checkin/verify", who.Token, map[string]string{"token": token})
	}

	call(t, http.StatusNotFound, http.MethodGet, qr, stranger.Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, qr, "", nil)
	tk := get[checkinTicket](t, qr, customer.Token)
	assert.Regexp(t, `^[0-9a-f]{32}$`, tk.Token)
	assert.Equal(t, tk.Token, get[checkinTicket](t, qr, customer.Token).Token, "tokennya tetap")

	assert.Equal(t, "TICKET_NOT_FOUND", scan(http.StatusNotFound, other, tk.Token).code())
	scan(http.StatusForbidden, customer, tk.Token)

	// Dua scan bersamaan: hanya satu yang tercatat sebagai kedatangan pertama.
	results := make([]checkinTicket, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() {
			status, e, err := send(http.MethodPost, gatewayURL+"/api/v1/owner/checkin/verify", owner.Token, map[string]string{"token": tk.Token})
			if assert.NoError(t, err) && assert.Equal(t, http.StatusOK, status, e.Message) {
				results[i] = decode[checkinTicket](t, e)
			}
		})
	}
	wg.Wait()
	assert.NotEqual(t, results[0].Already, results[1].Already)
	require.NotNil(t, results[0].CheckedInAt)
	assert.True(t, results[0].CheckedInAt.Equal(*results[1].CheckedInAt))
	assert.Equal(t, "RENTER Uji", results[0].Customer)
	assert.Equal(t, "CHECKED_IN", findBooking(t, customer, id).Status)

	again := decode[checkinTicket](t, scan(http.StatusOK, owner, strings.ToUpper(tk.Token)))
	assert.True(t, again.Already)
	assert.True(t, again.CheckedInAt.Equal(*results[0].CheckedInAt), "scan ulang tidak menimpa jam pertama")

	// Slotnya tetap terisi selama customer ada di lokasi.
	assert.Equal(t, "SLOT_TAKEN", call(t, http.StatusConflict, http.MethodPost, "/bookings", stranger.Token, bookingBody(s, 10, 12)).code())

	cancelled := confirmedBooking(t, customer, s, 14, 15)
	gone := get[checkinTicket](t, "/bookings/"+cancelled+"/checkin-qr", customer.Token)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+cancelled+"/cancel", customer.Token, map[string]string{})
	assert.Equal(t, "CHECKIN_CANCELLED", scan(http.StatusBadRequest, owner, gone.Token).code())

	// Booking yang lunas sebelum ada fitur ini mendapat token saat QR-nya pertama dibuka.
	old := confirmedBooking(t, customer, s, 16, 17)
	bookingSQL(t, `UPDATE bookings SET checkin_token = NULL WHERE id = $1`, old)
	assert.Regexp(t, `^[0-9a-f]{32}$`, get[checkinTicket](t, "/bookings/"+old+"/checkin-qr", customer.Token).Token)
}

func TestUlasanTerverifikasi(t *testing.T) {
	owner, other, customer, stranger := verifiedOwner(t), register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	came, noShow, future := confirmedBooking(t, customer, s, 9, 10), confirmedBooking(t, stranger, s, 11, 12), confirmedBooking(t, customer, s, 13, 14)
	write := func(want int, who account, booking string, rating int, photos ...string) envelope {
		t.Helper()
		return call(t, want, http.MethodPost, "/spaces/"+s.ID+"/reviews", who.Token,
			map[string]any{"booking_id": booking, "rating": rating, "comment": "Akustiknya bagus", "photo_urls": photos})
	}
	call(t, http.StatusOK, http.MethodPost, "/owner/checkin/verify", owner.Token, map[string]string{"token": get[checkinTicket](t, "/bookings/"+came+"/checkin-qr", customer.Token).Token})
	assert.Equal(t, "BOOKING_NOT_COMPLETED", write(http.StatusBadRequest, customer, came, 5).code(), "sudah check-in, tapi sesinya belum selesai")

	// booking-service menandai selesai sendiri, paling lama satu menit setelah sesinya lewat, walau customer-nya tidak pernah di-scan.
	finish(t, came)
	finish(t, noShow)
	require.Eventually(t, func() bool {
		return findBooking(t, customer, came).Status == "COMPLETED" && findBooking(t, stranger, noShow).Status == "COMPLETED"
	}, 80*time.Second, 2*time.Second)
	assert.Equal(t, "CONFIRMED", findBooking(t, customer, future).Status)

	canReview := func(who account, id string) bool {
		for _, b := range get[[]struct {
			ID        string `json:"id"`
			CanReview bool   `json:"can_review"`
		}](t, "/bookings/me", who.Token) {
			if b.ID == id {
				return b.CanReview
			}
		}
		return false
	}
	assert.True(t, canReview(customer, came))
	assert.False(t, canReview(customer, future))

	photo := func(name string, content []byte) (int, envelope) {
		return uploadFile(t, gatewayURL, "/bookings/"+came+"/review/photos", customer.Token, name, content)
	}
	status, e := photo("foto.png", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	assert.Equal(t, http.StatusUnsupportedMediaType, status)
	assert.Equal(t, "REVIEW_PHOTO_TYPE", e.code())
	status, e = photo("foto.png", pngOf(t, 40, 30))
	require.Equal(t, http.StatusCreated, status, e.Message)
	url := decode[struct {
		URL string `json:"image_url"`
	}](t, e).URL

	write(http.StatusNotFound, stranger, came, 1)
	write(http.StatusUnauthorized, account{}, came, 5)
	write(http.StatusBadRequest, customer, came, 0)
	write(http.StatusBadRequest, customer, came, 6)
	call(t, http.StatusBadRequest, http.MethodPost, "/spaces/"+s.ID+"/reviews", customer.Token, map[string]any{"booking_id": came, "comment": "Tanpa rating"})
	call(t, http.StatusNotFound, http.MethodPost, "/spaces/"+newSpace(t, owner, 0).ID+"/reviews", customer.Token, map[string]any{"booking_id": came, "rating": 5, "comment": "Space lain"})
	assert.Equal(t, rated{}, get[rated](t, "/spaces/"+s.Slug, ""), "yang ditolak tidak mengubah rating")
	first := decode[review](t, write(http.StatusCreated, customer, came, 5, url))
	assert.Equal(t, "RENTER U.", first.Reviewer, "nama asli disingkat")
	assert.Equal(t, []string{url}, first.PhotoURLs)
	assert.Equal(t, "REVIEW_EXISTS", write(http.StatusConflict, customer, came, 1).code())
	assert.False(t, canReview(customer, came))
	write(http.StatusCreated, stranger, noShow, 4)

	assert.Equal(t, rated{4.5, 2}, get[rated](t, "/spaces/"+s.Slug, ""))
	list := get[reviewPage](t, "/spaces/"+s.ID+"/reviews", "")
	assert.Equal(t, 2, list.Total)
	assert.False(t, list.HasMore)
	require.Len(t, list.Reviews, 2)
	assert.Equal(t, 4, list.Reviews[0].Rating, "terbaru dulu")
	assert.Empty(t, get[reviewPage](t, "/spaces/"+s.ID+"/reviews?page=2", "").Reviews)
	callFrom(t, "AU", http.StatusNotFound, "/spaces/"+s.ID+"/reviews")

	reply := func(want int, who account, text string) {
		t.Helper()
		call(t, want, http.MethodPost, "/owner/reviews/"+first.ID+"/reply", who.Token, map[string]string{"reply": text})
	}
	reply(http.StatusNotFound, other, "Bukan spaceku")
	reply(http.StatusForbidden, customer, "Aku customer")
	reply(http.StatusOK, owner, "Terima kasih!")
	reply(http.StatusOK, owner, "Terima kasih, sampai jumpa lagi!")
	mine := get[reviewPage](t, "/owner/reviews", owner.Token)
	require.Len(t, mine.Reviews, 2)
	require.NotNil(t, mine.Reviews[1].OwnerReply)
	assert.Equal(t, "Terima kasih, sampai jumpa lagi!", *mine.Reviews[1].OwnerReply)
	assert.Zero(t, get[reviewPage](t, "/owner/reviews", other.Token).Total)

	// Pendapatan dari sesi yang selesai siap ditarik; yang ditahan tinggal booking yang belum berlangsung.
	type totals struct {
		Revenue int64 `json:"total_revenue"`
		Pending int64 `json:"pending_payout"`
	}
	assert.Equal(t, totals{3 * share(1), share(1)}, get[struct {
		Totals []totals `json:"totals"`
	}](t, "/owner/finance", owner.Token).Totals[0])
}

// Trigger menghitung ulang rating untuk setiap ulasan yang ditambah, diubah, atau dihapus, dan ikut batal bersama transaksinya.
func TestRatingMengikutiUlasan(t *testing.T) {
	s := newSpace(t, register(t, "PROVIDER"), 0)
	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	add := func(rating int) error { // Koneksinya sendiri, supaya bisa dipanggil bersamaan.
		conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
		if err != nil {
			return err
		}
		defer conn.Close(t.Context())
		_, err = conn.Exec(t.Context(), `INSERT INTO space_reviews (booking_id, space_id, user_id, rating, comment) VALUES (gen_random_uuid(), $1, gen_random_uuid(), $2, 'Uji')`, s.ID, rating)
		return err
	}
	now := func() rated {
		t.Helper()
		return get[rated](t, "/spaces/"+s.Slug, "")
	}
	var kind string
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT format_type(atttypid, NULL) FROM pg_attribute WHERE attrelid = 'space_reviews'::regclass AND attname = 'rating'`).Scan(&kind))
	assert.Equal(t, "smallint", kind)
	assert.ErrorContains(t, add(0), "space_reviews_rating_check")
	assert.ErrorContains(t, add(6), "space_reviews_rating_check")

	var wg sync.WaitGroup
	for i := range 10 { // Rating 1 sampai 5, masing-masing dua, dikirim bersamaan.
		wg.Go(func() { assert.NoError(t, add(i%5+1)) })
	}
	wg.Wait()
	assert.Equal(t, rated{3, 10}, now())

	tx, err := conn.Begin(t.Context())
	require.NoError(t, err)
	_, err = tx.Exec(t.Context(), `DELETE FROM space_reviews WHERE space_id = $1`, s.ID)
	require.NoError(t, err)
	require.NoError(t, tx.Rollback(t.Context()))
	assert.Equal(t, rated{3, 10}, now())

	for _, step := range []struct {
		sql  string
		want rated
	}{
		{`DELETE FROM space_reviews WHERE space_id = $1 AND rating < 4`, rated{4.5, 4}},
		{`UPDATE space_reviews SET rating = 5 WHERE space_id = $1`, rated{5, 4}},
		{`DELETE FROM space_reviews WHERE space_id = $1`, rated{}},
	} {
		_, err := conn.Exec(t.Context(), step.sql, s.ID)
		require.NoError(t, err)
		assert.Equal(t, step.want, now(), step.sql)
	}
}

// Rating di daftar space dibulatkan satu desimal, dan filter serta urutannya memakai angka yang sama.
func TestRatingDiDaftarSpace(t *testing.T) {
	owner := register(t, "PROVIDER")
	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	const city = "Kota Uji Rating"
	names := map[string]string{}
	for _, r := range []struct {
		name  string
		avg   float64
		count int
	}{{"4,84 sedikit", 4.84, 2}, {"baru", 0, 0}, {"4,46", 4.46, 9}, {"4,8 banyak", 4.80, 12}, {"3,9", 3.94, 30}, {"4", 4, 1}} {
		s := newSpace(t, owner, 0, map[string]any{"location_city": city})
		_, err := conn.Exec(t.Context(), `UPDATE spaces SET avg_rating = $2, review_count = $3 WHERE id = $1`, s.ID, r.avg, r.count)
		require.NoError(t, err)
		names[s.ID] = r.name
	}
	type item struct {
		ID     string
		Avg    *float64 `json:"avg_rating"`
		Review *int     `json:"review_count"`
	}
	search := func(query string) (got []string, items []item) {
		items = get[[]item](t, "/spaces?city="+url.QueryEscape(city)+query, "")
		for _, s := range items {
			got = append(got, names[s.ID])
		}
		return got, items
	}
	sorted, items := search("&sort=rating_desc")
	assert.Equal(t, []string{"4,8 banyak", "4,84 sedikit", "4,46", "4", "3,9", "baru"}, sorted)
	for i, want := range []struct {
		avg   float64
		count int
	}{{4.8, 12}, {4.8, 2}, {4.5, 9}, {4, 1}, {3.9, 30}, {0, 0}} {
		require.NotNil(t, items[i].Avg)
		require.NotNil(t, items[i].Review)
		assert.Equal(t, want.avg, *items[i].Avg)
		assert.Equal(t, want.count, *items[i].Review)
	}
	for query, want := range map[string][]string{
		"&min_rating=1":   sorted[:5],
		"&min_rating=3":   sorted[:5],
		"&min_rating=4":   sorted[:4],
		"&min_rating=4.5": sorted[:3],
		"&min_rating=5":   nil,
		"&min_rating=0":   sorted,
	} {
		got, _ := search("&sort=rating_desc" + query)
		assert.Equal(t, want, got, query)
	}
	_, err = conn.Exec(t.Context(), `UPDATE spaces SET avg_rating = 0, review_count = 0 WHERE provider_id = $1`, owner.User.ID)
	require.NoError(t, err)
}

// Highlight di halaman utama berisi space dengan rating tertinggi, paling banyak tiga, tanpa space yang belum diulas.
func TestHighlightRatingTertinggi(t *testing.T) {
	owner := register(t, "PROVIDER")
	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	var want []string
	for i, r := range []struct {
		avg   float64
		count int
	}{{5, 900}, {5, 800}, {5, 700}, {4.8, 999}, {0, 0}} {
		s := newSpace(t, owner, 0)
		_, err := conn.Exec(t.Context(), `UPDATE spaces SET avg_rating = $2, review_count = $3 WHERE id = $1`, s.ID, r.avg, r.count)
		require.NoError(t, err)
		if i < 3 {
			want = append(want, s.ID)
		}
	}
	var got []string
	for _, s := range get[[]space](t, "/highlights", "") {
		got = append(got, s.ID)
	}
	require.GreaterOrEqual(t, len(got), len(want))
	assert.Equal(t, want, got[:len(want)])
	_, err = conn.Exec(t.Context(), `UPDATE spaces SET avg_rating = 0, review_count = 0 WHERE provider_id = $1`, owner.User.ID)
	require.NoError(t, err)
}
