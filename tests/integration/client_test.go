//go:build integration

package integration

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const password = "rahasia-integration-123"

type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code string `json:"code"`
	} `json:"error"`
}

func (e envelope) code() string {
	if e.Error == nil {
		return ""
	}
	return e.Error.Code
}

// send tidak menghentikan test, jadi aman dipanggil dari goroutine.
func send(method, target, token string, body any) (int, envelope, error) {
	var out envelope
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, out, err
	}
	req, err := http.NewRequest(method, target, bytes.NewReader(raw))
	if err != nil {
		return 0, out, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		// Skenario di sini menguji hal lain, jadi bukti PIN-nya dibuat langsung. Alur PIN sendiri diuji di pin_test.go.
		req.Header.Set("X-PIN-Token", pinFor(token))
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, out, err
	}
	defer res.Body.Close()
	return res.StatusCode, out, json.NewDecoder(res.Body).Decode(&out)
}

// call memanggil API publik lewat gateway dan memastikan statusnya.
func call(t *testing.T, want int, method, path, token string, body any) envelope {
	t.Helper()
	status, e, err := send(method, gatewayURL+"/api/v1"+path, token, body)
	require.NoError(t, err, "%s %s", method, path)
	require.Equal(t, want, status, "%s %s: %s %s", method, path, e.code(), e.Message)
	require.Equal(t, want < 300, e.Success)
	return e
}

func get[T any](t *testing.T, path, token string) T {
	t.Helper()
	return decode[T](t, call(t, http.StatusOK, http.MethodGet, path, token, nil))
}

// callFrom memanggil API publik seperti pengunjung dari negara tertentu, misalnya lewat VPN.
func callFrom(t *testing.T, country string, want int, path string) envelope {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1"+path, nil)
	require.NoError(t, err)
	req.Header.Set("CF-IPCountry", country)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	var e envelope
	require.NoError(t, json.NewDecoder(res.Body).Decode(&e))
	require.Equal(t, want, res.StatusCode, "%s dari %s: %s", path, country, e.Message)
	return e
}

func getFrom[T any](t *testing.T, country, path string) T {
	t.Helper()
	return decode[T](t, callFrom(t, country, http.StatusOK, path))
}

func decode[T any](t *testing.T, e envelope) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(e.Data, &v))
	return v
}

type account struct {
	Token   string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	User  struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
		FullName string `json:"full_name"`
	} `json:"user"`
}

func login(t *testing.T, path, identifier, pass string) account {
	t.Helper()
	a := decode[account](t, call(t, http.StatusOK, http.MethodPost, path, "", map[string]string{"identifier": identifier, "password": pass}))
	// Admin hanya punya satu sesi, jadi login ulang superadmin menggantikan sesi yang dibagi antar test.
	if a.User.ID == superadminSession.User.ID {
		superadminSession = a
	}
	return a
}

var superadminSession account

// superadmin login sekali saja, supaya batas percobaan login di gateway tidak habis.
func superadmin(t *testing.T) account {
	t.Helper()
	if superadminSession.Token == "" {
		superadminSession = login(t, "/auth/admin/login", env["ADMIN_SEED_EMAIL"], env["ADMIN_SEED_PASSWORD"])
	}
	return superadminSession
}

// register langsung ke auth-service dengan alasan yang sama.
func register(t *testing.T, role string) account {
	t.Helper()
	return registerIn(t, role, "")
}

// registerIn mendaftarkan akun di negara tertentu. Kosong berarti negara bawaan.
func registerIn(t *testing.T, role, country string) account {
	t.Helper()
	status, e, err := send(http.MethodPost, authURL+"/api/v1/auth/register", "", map[string]string{
		"full_name": role + " Uji", "email": strings.ToLower(role + "-" + rand.Text() + "@test.local"), "password": password, "role": role, "registered_country": country, "owner_display_name": "Toko " + role,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, status, e.Message)
	return decode[account](t, e)
}

func setActive(t *testing.T, id string, active bool) {
	t.Helper()
	call(t, http.StatusOK, http.MethodPatch, "/admin/users/"+id+"/status", superadmin(t).Token, map[string]bool{"is_active": active})
}

type space struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	IsAvailable bool   `json:"is_available"`
	Rooms       []room `json:"rooms"`
}

type room struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price_per_hour"`
	IsActive bool   `json:"is_active"`
}

const pricePerHour = 100_000

// paid adalah tagihan customer tanpa voucher: sewa, PPN 11%, dan biaya admin Rp5.000. share adalah bagian owner setelah komisi 25%.
func paid(hours int64) int64 { return hours*pricePerHour*111/100 + 5000 }

// refund adalah uang yang kembali kalau pembatalannya disetujui: semuanya kecuali biaya admin.
func refund(hours int64) int64 { return paid(hours) - 5000 }
func share(hours int64) int64  { return hours * pricePerHour * 75 / 100 }

// newSpace membuat space yang sudah disetujui admin, buka tiap hari 09.00 sampai 21.00 WIB. override mengganti isi formulirnya.
func newSpace(t *testing.T, owner account, bufferMinutes int, override ...map[string]any) space {
	t.Helper()
	categories := get[[]struct{ ID string }](t, "/categories", "")
	media := []map[string]string{{"media_type": "VIDEO", "url": "/seed/uji.mp4"}}
	for i := range 5 {
		media = append(media, map[string]string{"media_type": "IMAGE", "url": fmt.Sprintf("/seed/uji-%d.jpg", i)})
	}
	hours := []map[string]any{}
	for d := range 7 {
		hours = append(hours, map[string]any{"day_of_week": d, "open_time": "09:00", "close_time": "21:00"})
	}
	body := map[string]any{
		"category_id": categories[0].ID, "title": "Ruang Uji", "description": "Untuk integration test", "area_sqm": 20,
		"max_capacity": 5, "price_per_hour": pricePerHour, "min_duration_hours": 1, "buffer_minutes": bufferMinutes,
		"location_city": "Bandung", "address": "Jl. Uji 1", "media": media, "operating_hours": hours,
	}
	for _, fields := range override {
		maps.Copy(body, fields)
	}
	s := decode[space](t, call(t, http.StatusCreated, http.MethodPost, "/spaces", owner.Token, body))
	asVerified(t, owner.User.ID, func() {
		call(t, http.StatusOK, http.MethodPatch, "/admin/spaces/"+s.ID, superadmin(t).Token, map[string]bool{"is_active": true})
	})
	return s
}

// listed memeriksa apakah space tampil di pencarian publik.
func listed(t *testing.T, s space) bool {
	t.Helper()
	for _, x := range get[[]space](t, "/spaces", "") {
		if x.ID == s.ID {
			return true
		}
	}
	return false
}

// at mengembalikan jam WIB pada dua hari dari sekarang.
func at(hour int) time.Time {
	wib := time.FixedZone("WIB", 7*3600)
	d := time.Now().In(wib).AddDate(0, 0, 2)
	return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, wib)
}

func bookingBody(s space, from, to int) map[string]string {
	return map[string]string{"space_id": s.ID, "start_time": at(from).Format(time.RFC3339), "end_time": at(to).Format(time.RFC3339)}
}

type created struct {
	Booking struct {
		ID         string `json:"id"`
		TotalPrice int64  `json:"total_price"`
		Status     string `json:"status"`
	} `json:"booking"`
	PaymentURL string `json:"payment_url"`
}

// confirmedBooking membuat booking lalu membayarnya di payment-mock-service, yang mengirim webhook bertanda tangan.
func confirmedBooking(t *testing.T, customer account, s space, from, to int) string {
	t.Helper()
	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, from, to)))
	res, err := http.PostForm(b.PaymentURL, url.Values{"result": {"success"}, "method": {"QRIS"}})
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "CONFIRMED", findBooking(t, customer, b.Booking.ID).Status)
	return b.Booking.ID
}

type cancellation struct {
	ID        string `json:"id"`
	BookingID string `json:"booking_id"`
	Status    string `json:"status"`
}

type myBooking struct {
	ID             string        `json:"id"`
	Status         string        `json:"status"`
	SpaceID        string        `json:"space_id"`
	SpaceSlug      string        `json:"space_slug"`
	SpaceAvailable bool          `json:"space_available"`
	Cancellation   *cancellation `json:"cancellation"`
}

// settle menandai booking yang belum dibayar sebagai lunas, supaya customer tidak tertahan batas booking belum dibayar.
func settle(t *testing.T, customers ...account) {
	t.Helper()
	for _, c := range customers {
		bookingSQL(t, `UPDATE bookings SET status = 'CONFIRMED' WHERE renter_id = $1 AND status = 'PENDING_PAYMENT'`, c.User.ID)
	}
}

func findBooking(t *testing.T, customer account, id string) myBooking {
	t.Helper()
	for _, b := range get[[]myBooking](t, "/bookings/me", customer.Token) {
		if b.ID == id {
			return b
		}
	}
	require.Fail(t, "booking tidak ada di /bookings/me", id)
	return myBooking{}
}
