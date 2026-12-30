//go:build integration

package integration

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// parallel menjalankan n permintaan sekaligus dan menghitung status jawabannya.
func parallel(t *testing.T, n int, do func(i int) (int, error)) map[int]int {
	t.Helper()
	var wg sync.WaitGroup
	var mu sync.Mutex
	out, start := map[int]int{}, make(chan struct{})
	for i := range n {
		wg.Go(func() {
			<-start
			status, err := do(i)
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			out[status]++
		})
	}
	close(start)
	wg.Wait()
	return out
}

func bookingRow(t *testing.T, id string, dest ...any) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), bookingDSN)
	require.NoError(t, err)
	defer conn.Close(t.Context())
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT status, COALESCE(payment_ref_id, ''), total_price, currency,
		COALESCE(invoice_number, ''), reschedule_count, COALESCE(original_start_at, start_time) FROM bookings WHERE id = $1`, id).Scan(dest...))
}

type row struct {
	status, ref, currency, invoice string
	total                          int64
	moves                          int
	original                       time.Time
}

func readBooking(t *testing.T, id string) (r row) {
	t.Helper()
	bookingRow(t, id, &r.status, &r.ref, &r.total, &r.currency, &r.invoice, &r.moves, &r.original)
	return r
}

// paidWebhook mengirim webhook lunas bertanda tangan langsung ke booking-service.
func paidWebhook(id string, b row) (int, error) {
	body, err := json.Marshal(map[string]any{"payment_ref": b.ref, "booking_id": id, "amount": b.total, "currency": b.currency, "status": "PAID"})
	if err != nil {
		return 0, err
	}
	mac := hmac.New(sha256.New, []byte(webhookSecret))
	mac.Write(body)
	req, err := http.NewRequest(http.MethodPost, bookingURL+"/internal/webhooks/payment", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", hex.EncodeToString(mac.Sum(nil)))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	return res.StatusCode, res.Body.Close()
}

func pending(t *testing.T, customer account, s space, from, to int) string {
	t.Helper()
	return decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, from, to))).Booking.ID
}

func TestWebhookLunasBersamaan(t *testing.T) {
	customer := register(t, "RENTER")
	id := pending(t, customer, newSpace(t, register(t, "PROVIDER"), 0), 9, 11)
	b := readBooking(t, id)

	got := parallel(t, 10, func(int) (int, error) { return paidWebhook(id, b) })
	assert.Equal(t, map[int]int{http.StatusOK: 10}, got)
	after := readBooking(t, id)
	assert.Equal(t, "CONFIRMED", after.status)
	_, err := paidWebhook(id, b)
	require.NoError(t, err)
	assert.Equal(t, after.invoice, readBooking(t, id).invoice, "nomor invoice tidak diganti")
}

// Webhook datang untuk hold yang sudah lewat batas, bersamaan dengan orang lain yang membooking jam itu: pembayaran terlambat tidak
// menghidupkan booking, dan slotnya jadi milik yang baru.
func TestWebhookLawanKedaluwarsa(t *testing.T) {
	owner := register(t, "PROVIDER")
	for range 3 {
		s := newSpace(t, owner, 0)
		first, second := register(t, "RENTER"), register(t, "RENTER")
		id := pending(t, first, s, 9, 11)
		bookingSQL(t, `UPDATE bookings SET created_at = now() - interval '21 minutes' WHERE id = $1`, id)
		b := readBooking(t, id)

		var hook, book int
		parallel(t, 2, func(i int) (status int, err error) {
			if i == 0 {
				hook, err = paidWebhook(id, b)
				return hook, err
			}
			book, _, err = send(http.MethodPost, gatewayURL+"/api/v1/bookings", second.Token, bookingBody(s, 9, 11))
			return book, err
		})
		assert.Equal(t, "CANCELLED", readBooking(t, id).status)
		assert.Equal(t, http.StatusCreated, book)
		assert.NotEqual(t, http.StatusOK, hook)
	}
}

// Lewat batas bayar tapi slotnya masih kosong: tetap ditolak. Yang hanya terlambat dalam toleransi masih diterima.
func TestBatasWaktuBayar(t *testing.T) {
	owner := register(t, "PROVIDER")
	for _, x := range []struct {
		age, status string
		code        int
	}{{"17 minutes", "CONFIRMED", http.StatusOK}, {"21 minutes", "CANCELLED", http.StatusConflict}} {
		customer := register(t, "RENTER")
		id := pending(t, customer, newSpace(t, owner, 0), 9, 11)
		bookingSQL(t, `UPDATE bookings SET created_at = now() - $2::interval WHERE id = $1`, id, x.age)
		got, err := paidWebhook(id, readBooking(t, id))
		require.NoError(t, err)
		assert.Equal(t, x.code, got, x.age)
		assert.Equal(t, x.status, readBooking(t, id).status, x.age)
	}
}

func TestRescheduleDanBatalBersamaan(t *testing.T) {
	owner := register(t, "PROVIDER")
	for range 3 {
		customer := register(t, "RENTER")
		id := confirmedBooking(t, customer, newSpace(t, owner, 0), 9, 11)
		before := readBooking(t, id)

		var moved, cancelled int
		var mu sync.Mutex
		parallel(t, 8, func(i int) (int, error) {
			path, body := "/reschedule", any(moveTo(11+i%3*2))
			if i%2 == 1 {
				path, body = "/cancel", map[string]string{"reason": "uji paralel"}
			}
			status, _, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings/"+id+path, customer.Token, body)
			mu.Lock()
			defer mu.Unlock()
			if status == http.StatusOK && i%2 == 0 {
				moved++
			} else if status == http.StatusOK {
				cancelled++
			}
			return status, err
		})
		after := readBooking(t, id)
		assert.LessOrEqual(t, moved, 1)
		assert.LessOrEqual(t, cancelled, 1)
		assert.Equal(t, moved, after.moves)
		assert.True(t, before.original.Equal(after.original), "jadwal asli tidak tertimpa")
	}
}
