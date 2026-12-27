package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

const payoutID = "55555555-5555-4555-8555-555555555555"

func allWeek(open, close string) (hours []models.OperatingHours) {
	for d := range 7 {
		hours = append(hours, models.OperatingHours{DayOfWeek: d, OpenTime: open, CloseTime: close})
	}
	return hours
}

// ledger memakai aturan dompet yang sama dengan repository (models.Wallet dan Payout.Decide). Penguncian barisnya diuji di tests/integration.
type ledger struct {
	wallet  models.Wallet
	payouts map[string]models.Payout
}

func (l *ledger) PayoutBalances(context.Context, string) ([]models.PayoutBalance, error) {
	return []models.PayoutBalance{{Currency: "IDR", Available: l.wallet.Available()}}, nil
}

func (l *ledger) CreatePayout(_ context.Context, p models.Payout) (models.Payout, error) {
	w, err := l.wallet.Withdraw(p.Amount)
	if err != nil {
		return p, err
	}
	p.ID, p.Status = payoutID, models.PayoutPending
	l.wallet, l.payouts = w, map[string]models.Payout{p.ID: p}
	return p, nil
}

func (l *ledger) DecidePayout(_ context.Context, id, admin string, d models.PayoutDecision) (models.Payout, error) {
	p, ok := l.payouts[id]
	if !ok {
		return p, repository.ErrPayoutNotFound
	}
	w, err := p.Decide(l.wallet, d.Status, admin)
	if err != nil {
		return p, err
	}
	p.Status, p.AdminNote, p.ProcessedBy = d.Status, &d.Note, &admin
	l.wallet, l.payouts[id] = w, p
	return p, nil
}

func (l *ledger) Payouts(_ context.Context, owner, _ string) (list []models.Payout, _ error) {
	for _, p := range l.payouts {
		if owner == "" || p.OwnerID == owner {
			list = append(list, p)
		}
	}
	return list, nil
}

func (l *ledger) PlatformTotals(context.Context) ([]models.PlatformTotals, error) {
	return []models.PlatformTotals{{Currency: "IDR", GMV: 900_000, Success: 4, Cancelled: 1, VoucherSubsidy: 50_000, VoucherAttempts: 4, VoucherSuccess: 3}}, nil
}
func (l *ledger) PlatformMonths(context.Context, string) ([]models.PlatformMonth, error) {
	return []models.PlatformMonth{{Currency: "IDR", Month: time.Now().UTC().Format("2006-01"), GMV: 900_000, Success: 4, Cancelled: 1}}, nil
}
func (l *ledger) TopVouchers(context.Context, int) ([]models.VoucherUse, error) {
	return []models.VoucherUse{{Currency: "IDR", Code: "HEMAT", Attempts: 4, Success: 3}}, nil
}
func (l *ledger) OwnerMonths(context.Context, string, string) ([]models.CurrencyMonth, error) {
	return []models.CurrencyMonth{{Currency: "IDR", Month: time.Now().UTC().Format("2006-01"), Revenue: 300_000}}, nil
}
func (l *ledger) BookedHours(context.Context, string) (map[string]float64, error) {
	return map[string]float64{spaceID: 31}, nil
}
func (l *ledger) StartHours(context.Context, string, string) (map[int]int64, error) {
	return map[int]int64{10: 3, 6: 1}, nil
}
func (l *ledger) Stats(context.Context, string) (map[string]models.SpaceStats, error) {
	return map[string]models.SpaceStats{spaceID: {TotalBookings: 4}}, nil
}

func TestPayoutMengurangiDanMengembalikanSaldo(t *testing.T) {
	c, s := newClient(t)
	s.wallet = models.Wallet{Earned: 500_000}
	const owner, admin = "spaceowner:payee", "superadmin:admin"

	for name, tc := range map[string]struct {
		who, body, code string
		status          int
	}{
		"melebihi saldo":               {owner, `{"amount":500001}`, "PAYOUT_BALANCE", http.StatusBadRequest},
		"nol":                          {owner, `{"amount":0}`, "PAYOUT_AMOUNT", http.StatusBadRequest},
		"negatif":                      {owner, `{"amount":-5}`, "PAYOUT_AMOUNT", http.StatusBadRequest},
		"mata uang asing":              {owner, `{"amount":5,"currency":"USD"}`, "INVALID_JSON", http.StatusBadRequest},
		"belum punya rekening":         {"spaceowner:nobank", `{"amount":5}`, "PAYOUT_BANK_MISSING", http.StatusBadRequest},
		"identitas belum terverifikasi": {"spaceowner:owner", `{"amount":5}`, "PAYOUT_KYC", http.StatusForbidden},
		"customer biasa":               {"customer:payee", `{"amount":5}`, "FORBIDDEN", http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			res := c.do(tc.who, http.MethodPost, "/owner/payouts", tc.body)
			assert.Equal(t, tc.status, res.Code)
			assert.Contains(t, res.Body.String(), `"`+tc.code+`"`)
		})
	}
	require.Equal(t, int64(500_000), s.wallet.Available(), "permintaan yang ditolak tidak mengurangi saldo")

	res := c.do(owner, http.MethodPost, "/owner/payouts", `{"amount":300000}`)
	require.Equal(t, http.StatusCreated, res.Code, res.Body.String())
	assert.NotContains(t, res.Body.String(), "1234567890", "owner hanya melihat nomor yang disamarkan")
	assert.Equal(t, int64(200_000), s.wallet.Available())
	assert.Equal(t, http.StatusBadRequest, c.do(owner, http.MethodPost, "/owner/payouts", `{"amount":200001}`).Code)

	path := "/admin/payouts/" + payoutID
	assert.Equal(t, http.StatusNotFound, c.do(owner, http.MethodGet, "/admin/payouts", "").Code)
	assert.Equal(t, http.StatusNotFound, c.do(owner, http.MethodPatch, path, `{"status":"PAID"}`).Code)
	assert.Contains(t, c.do(admin, http.MethodGet, "/admin/payouts", "").Body.String(), "1234567890", "admin butuh nomor lengkap untuk transfer")
	assert.Equal(t, http.StatusUnprocessableEntity, c.do(admin, http.MethodPatch, path, `{"status":"REJECTED"}`).Code, "penolakan wajib beralasan")
	assert.Equal(t, http.StatusOK, c.do(admin, http.MethodPatch, path, `{"status":"PROCESSING"}`).Code)
	assert.Equal(t, int64(200_000), s.wallet.Available())

	assert.Equal(t, http.StatusOK, c.do(admin, http.MethodPatch, path, `{"status":"REJECTED","admin_note":"Rekening ditutup"}`).Code)
	assert.Equal(t, int64(500_000), s.wallet.Available(), "saldo kembali utuh")
	assert.Equal(t, http.StatusConflict, c.do(admin, http.MethodPatch, path, `{"status":"REJECTED","admin_note":"lagi"}`).Code)
	assert.Equal(t, int64(500_000), s.wallet.Available(), "saldo tidak kembali dua kali")
	mine := c.do(owner, http.MethodGet, "/owner/payouts", "").Body.String()
	assert.Contains(t, mine, "Rekening ditutup")
	assert.NotContains(t, mine, "1234567890")
}

func TestAnalyticsAdminTersembunyiDanAkurat(t *testing.T) {
	c, _ := newClient(t)
	for _, who := range []string{"", "customer:x", "spaceowner:payee"} {
		assert.Equal(t, http.StatusNotFound, c.do(who, http.MethodGet, "/admin/analytics", "").Code, who)
	}
	res := c.do("co_admin:x", http.MethodGet, "/admin/analytics", "")
	require.Equal(t, http.StatusOK, res.Code)
	var out struct{ Data []models.PlatformAnalytics }
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out))
	require.Len(t, out.Data, 1)
	a := out.Data[0]
	assert.Equal(t, int64(900_000), a.GMV)
	assert.Equal(t, "75", a.Conversion.String())
	assert.Equal(t, "75", a.Vouchers[0].Percent.String())
	assert.Len(t, a.Months, models.AnalyticsMonths)
}

func TestAnalyticsOwner(t *testing.T) {
	c, _ := newClient(t)
	assert.Equal(t, http.StatusUnauthorized, c.do("", http.MethodGet, "/owner/analytics", "").Code)
	res := c.do("spaceowner:payee", http.MethodGet, "/owner/analytics", "")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	var out struct{ Data models.Analytics }
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out))
	a, days := out.Data, time.Now().UTC()
	month := time.Date(days.Year(), days.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	assert.Equal(t, int64(4), a.TotalBookings, "angka lama tetap ada")
	assert.Equal(t, int64(300_000), a.Revenue[0].ThisMonth)
	assert.Equal(t, 31.0, a.BookedHours)
	assert.InDelta(t, float64(month*10), a.Rooms[0].OpenHours, 10) // Bulan di Jakarta bisa sudah berganti.
	assert.Equal(t, a.Occupancy, a.Rooms[0].Percent)
	assert.Equal(t, models.HourCount{Hour: 6, Bookings: 1}, a.PeakHours[0], "jam di luar 08-22 tidak hilang")
	assert.Equal(t, 22, a.PeakHours[len(a.PeakHours)-1].Hour)
}
