package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/services"
)

const (
	secret  = "rahasia-uji-rahasia-uji-rahasia-uji"
	paidID  = "11111111-1111-4111-8111-111111111111"
	holdID  = "22222222-2222-4222-8222-222222222222"
	otherID = "33333333-3333-4333-8333-333333333333"
	spaceID = "44444444-4444-4444-8444-444444444444"
)

// unused membuat method Store yang tidak dipakai test tetap ada, satu tingkat di bawah ledger.
type unused struct{ services.Store }

// store menyimpan voucher di memori dengan aturan kepemilikan yang sama seperti query-nya.
type store struct {
	unused
	vouchers map[string]models.Voucher
	reports  []string // owner yang laporannya diminta
	tiers    int
	bookings map[string]models.Booking // dipakai changes_test.go
	refunds  []models.Refund
	ledger            // dipakai payouts_test.go
}

func (s *store) ByID(_ context.Context, id string) (models.Booking, error) {
	if b, ok := s.bookings[id]; ok {
		return b, nil
	}
	at := time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC)
	b := models.Booking{ID: id, RenterID: "customer", SpaceTitle: "Ruang", Currency: "IDR", Timezone: "Asia/Jakarta", StartTime: at, EndTime: at.Add(time.Hour),
		DurationHours: 1, Status: models.StatusPending, Price: models.Calculate(100_000, 0, models.Fees{Admin: 5000, Tax: 1100}, 2500, nil)}
	switch id {
	case paidID:
		invoice := "INV-ID-202612-0001"
		b.Status, b.InvoiceNumber, b.PaidAt = models.StatusConfirmed, &invoice, &at
	case holdID:
	default:
		return b, repository.ErrNotFound
	}
	return b, nil
}

func (s *store) find(role, user, id string) (models.Voucher, error) {
	v, ok := s.vouchers[id]
	if !ok || v.CreatedByRole != role || role == models.VoucherByOwner && v.CreatedBy != user {
		return models.Voucher{}, repository.ErrVoucherNotFound
	}
	return v, nil
}

func (s *store) Voucher(_ context.Context, role, user, id string) (models.Voucher, error) { return s.find(role, user, id) }

func (s *store) SaveVoucher(_ context.Context, role, user, id string, in models.VoucherInput) (models.Voucher, error) {
	if id == "" {
		id = otherID
	} else if _, err := s.find(role, user, id); err != nil {
		return models.Voucher{}, err
	}
	s.vouchers[id] = models.Voucher{ID: id, VoucherInput: in, CreatedByRole: role, CreatedBy: user}
	return s.vouchers[id], nil
}

func (s *store) DeleteVoucher(_ context.Context, role, user, id string) error {
	_, err := s.find(role, user, id)
	return err
}

func (s *store) TicketRevenue(context.Context, time.Time) ([]models.TicketRevenue, error) {
	return nil, nil
}

func (s *store) ReportTotals(_ context.Context, owner string, _ time.Time) ([]models.ReportTotals, error) {
	s.reports = append(s.reports, owner)
	return []models.ReportTotals{{Currency: "IDR", Transactions: 1, Subtotal: 100_000}}, nil
}
func (s *store) ReportRows(context.Context, string, time.Time, int) ([]models.ReportRow, error) {
	return []models.ReportRow{{InvoiceNumber: "INV-ID-202612-0001", Currency: "IDR", Timezone: "Asia/Jakarta", PayoutStatus: models.PayoutReady}}, nil
}
func (s *store) OwnerTiers(context.Context, string, string) ([]models.TierStatus, error) {
	return []models.TierStatus{{Currency: "IDR", Rate: 2000}}, nil
}
func (s *store) SaveTiers(context.Context, models.TiersInput) error { s.tiers++; return nil }
func (s *store) Tiers(context.Context, string) ([]models.CommissionTier, error) {
	return []models.CommissionTier{}, nil
}

type client struct {
	t *testing.T
	r *gin.Engine
}

func newClient(t *testing.T) (client, *store) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := any([]models.UserInfo{{ID: "customer", Name: "Sari"}, {ID: "owner", Name: "Bima"}, {ID: "payee", Name: "Dewi", KYCVerified: true}, {ID: "nobank", KYCVerified: true}})
		switch {
		case strings.HasPrefix(r.URL.Path, "/internal/space-summaries"):
			data = []models.SpaceSummary{{ID: spaceID, OwnerID: "owner", Address: "Jl. Uji 1, Bandung"}}
		case strings.HasPrefix(r.URL.Path, "/internal/spaces/"):
			data = spaceRules()
		case strings.HasSuffix(r.URL.Path, "/bank-account"):
			data = nil
			if !strings.Contains(r.URL.Path, "nobank") {
				data = models.BankAccount{BankName: "Bank Uji", AccountNumber: "1234567890", AccountHolder: "DEWI", IsVerified: true}
			}
		case strings.HasSuffix(r.URL.Path, "/room-schedules"):
			data = []models.RoomSchedule{{RoomID: spaceID, Name: "Ruang A", SpaceTitle: "Ruang", Timezone: "Asia/Jakarta", OperatingHours: allWeek("09:00", "19:00")}}
		case r.URL.Path == "/internal/rooms/"+spaceID+"/calendar":
			var in struct{ Token string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.Token != feedToken {
				w.WriteHeader(http.StatusNotFound)
			}
			data = map[string]string{"title": "Ruang", "location": "Jl. Uji 1, Bandung"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(upstream.Close)
	cfg := config.Config{JWTSecret: secret, AuthServiceURL: upstream.URL, SpaceServiceURL: upstream.URL,
		Region: config.Region{Country: "ID", Currency: "IDR", DefaultLocale: "id", Mode: config.ModeRegional}, Payment: config.Payment{Provider: "dummy"}}
	s := &store{vouchers: map[string]models.Voucher{}}
	r := gin.New()
	Routes(r, services.NewBookings(cfg, s, silentBus{}, s), cfg)
	return client{t, r}, s
}

// do mengirim request sebagai "role:id". Kosong berarti tanpa login.
func (c client) do(who, method, path, body string) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	if role, id, ok := strings.Cut(who, ":"); ok {
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": id, "role": role, "typ": "access", "exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte(secret))
		require.NoError(c.t, err)
		req.Header.Set("Authorization", "Bearer "+token)
		pin, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": id, "typ": "pin", "exp": time.Now().Add(time.Minute).Unix()}).SignedString([]byte(secret))
		require.NoError(c.t, err)
		req.Header.Set("X-PIN-Token", pin)
	}
	w := httptest.NewRecorder()
	c.r.ServeHTTP(w, req)
	return w
}

func TestReceipt(t *testing.T) {
	c, _ := newClient(t)
	for _, tc := range []struct {
		who, id string
		want    int
	}{
		{"customer:customer", paidID, 200}, {"superadmin:a", paidID, 200}, {"co_admin:b", paidID, 200},
		{"customer:lain", paidID, 404}, {"spaceowner:owner", paidID, 404}, {"", paidID, 401},
		{"customer:customer", holdID, 409}, {"customer:lain", holdID, 404}, {"customer:customer", otherID, 404}, {"customer:customer", "bukan-uuid", 404},
	} {
		w := c.do(tc.who, "GET", "/bookings/"+tc.id+"/receipt?lang=en", "")
		assert.Equal(t, tc.want, w.Code, "%s %s", tc.who, tc.id)
		if tc.want == 200 {
			assert.True(t, strings.HasPrefix(w.Body.String(), "%PDF-"))
			assert.Equal(t, `attachment; filename="INV-ID-202612-0001.pdf"`, w.Header().Get("Content-Disposition"))
			assert.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		} else {
			assert.NotContains(t, w.Body.String(), "INV-")
		}
	}
}

func TestLaporanHanyaMilikSendiri(t *testing.T) {
	c, s := newClient(t)
	for _, format := range []string{"", "csv", "pdf"} {
		w := c.do("spaceowner:owner", "GET", "/owner/reports/finance?month=12&year=2026&owner_id=lain&format="+format, "")
		require.Equal(t, 200, w.Code, w.Body.String())
		w = c.do("superadmin:a", "GET", "/admin/reports/finance?format="+format, "")
		require.Equal(t, 200, w.Code)
		if format == "csv" {
			assert.Equal(t, "text/csv; charset=utf-8", w.Header().Get("Content-Type"))
			assert.Contains(t, w.Body.String(), "INV-ID-202612-0001")
		}
		if format == "pdf" {
			assert.True(t, strings.HasPrefix(w.Body.String(), "%PDF-"))
		}
	}
	assert.Equal(t, []string{"owner", "", "owner", "", "owner", ""}, s.reports)

	// Identitas owner ini belum terverifikasi, jadi uangnya masih ditahan.
	assert.Contains(t, c.do("spaceowner:owner", "GET", "/owner/reports/finance", "").Body.String(), `"payout_status":"HELD"`)
	assert.Equal(t, 403, c.do("customer:customer", "GET", "/owner/reports/finance", "").Code)
	for _, q := range []string{"month=13", "month=0", "month=x", "year=1", "format=exe"} {
		assert.Equal(t, 400, c.do("spaceowner:owner", "GET", "/owner/reports/finance?"+q, "").Code, q)
	}
}

func TestRuteAdminTersembunyi(t *testing.T) {
	c, s := newClient(t)
	for _, who := range []string{"", "customer:customer", "spaceowner:owner"} {
		for _, route := range []string{"GET /admin/vouchers", "POST /admin/vouchers", "PATCH /admin/vouchers/" + paidID, "DELETE /admin/vouchers/" + paidID,
			"GET /admin/commission-tiers", "PUT /admin/commission-tiers", "GET /admin/reports/finance", "GET /admin/reports/finance?format=csv"} {
			method, path, _ := strings.Cut(route, " ")
			assert.Equal(t, 404, c.do(who, method, path, "{}").Code, "%s %s", who, route)
		}
	}
	assert.Empty(t, s.reports)
	body := `{"currency":"IDR","tiers":[{"min_monthly_revenue":0,"commission_rate":%s}]}`
	assert.Equal(t, 422, c.do("superadmin:a", "PUT", "/admin/commission-tiers", strings.Replace(body, "%s", "30", 1)).Code)
	assert.Zero(t, s.tiers)
	assert.Equal(t, 403, c.do("co_admin:b", "PUT", "/admin/commission-tiers", strings.Replace(body, "%s", "20", 1)).Code)
	assert.Zero(t, s.tiers, "co_admin hanya membaca")
	assert.Equal(t, 200, c.do("superadmin:a", "PUT", "/admin/commission-tiers", strings.Replace(body, "%s", "20", 1)).Code)
	assert.Equal(t, 1, s.tiers)
}

func TestVoucherMilikSendiri(t *testing.T) {
	c, s := newClient(t)
	const body = `{"code":"hemat20","name":"Hemat","discount_percent":20,"max_discount_amount":50000,"created_by_role":"admin","used_count":9,"space_id":"` + spaceID + `"}`
	w := c.do("spaceowner:owner", "POST", "/owner/vouchers", body)
	require.Equal(t, 201, w.Code, w.Body.String())
	v := s.vouchers[otherID]
	assert.Equal(t, []any{"HEMAT20", models.VoucherByOwner, "owner", int32(0)}, []any{v.Code, v.CreatedByRole, v.CreatedBy, v.UsedCount}, "pembuat dan pemakaian tidak bisa dikirim")

	path := "/owner/vouchers/" + otherID
	assert.Equal(t, 404, c.do("spaceowner:lain", "PATCH", path, `{"is_active":false}`).Code)
	assert.Equal(t, 404, c.do("spaceowner:lain", "DELETE", path, "").Code)
	assert.Equal(t, 404, c.do("superadmin:a", "PATCH", "/admin/vouchers/"+otherID, `{"is_active":false}`).Code, "voucher owner bukan voucher platform")
	require.Equal(t, 200, c.do("spaceowner:owner", "PATCH", path, `{"is_active":false,"max_discount_amount":null}`).Code)
	v = s.vouchers[otherID]
	assert.False(t, *v.IsActive)
	assert.Nil(t, v.MaxDiscount)
	assert.Equal(t, models.Rate(2000), v.Percent, "field yang tidak dikirim tetap")

	assert.Equal(t, 422, c.do("spaceowner:owner", "POST", "/owner/vouchers", strings.Replace(body, spaceID, paidID, 1)).Code, "space orang lain")
	require.Equal(t, 201, c.do("superadmin:a", "POST", "/admin/vouchers", body).Code)
	assert.Nil(t, s.vouchers[otherID].SpaceID, "voucher platform tidak terikat satu space")
}
