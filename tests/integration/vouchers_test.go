//go:build integration

package integration

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type price struct {
	Subtotal int64  `json:"subtotal_amount"`
	Discount int64  `json:"discount_amount"`
	AdminFee int64  `json:"admin_fee_amount"`
	Tax      int64  `json:"tax_amount"`
	Total    int64  `json:"total_paid_amount"`
	Code     string `json:"voucher_code"`
	Invoice  string `json:"invoice_number"`
}

type voucher struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Used      int    `json:"used_count"`
	Activated bool   `json:"activated"`
}

type report struct {
	Totals []struct {
		Currency   string `json:"currency"`
		Subtotal   int64  `json:"subtotal_amount"`
		Subsidy    int64  `json:"platform_discount"`
		Owner      int64  `json:"owner_discount"`
		Commission int64  `json:"commission_amount"`
		Net        int64  `json:"owner_net_amount"`
		AdminFee   int64  `json:"admin_fee_amount"`
		Tax        int64  `json:"tax_amount"`
		Refunded   int64  `json:"refunded_amount"`
	} `json:"totals"`
	Rows []struct {
		ID      string  `json:"booking_id"`
		Invoice string  `json:"invoice_number"`
		Rate    float64 `json:"commission_rate"`
		Net     int64   `json:"owner_net_amount"`
	} `json:"transactions"`
	Tiers []struct {
		Revenue int64   `json:"revenue_30_days"`
		Rate    float64 `json:"commission_rate"`
		Next    *struct {
			Rate float64 `json:"commission_rate"`
		} `json:"next"`
	} `json:"tiers"`
}

func newVoucher(t *testing.T, path, token string, fields map[string]any) voucher {
	t.Helper()
	body := map[string]any{"name": "Voucher uji", "discount_percent": 20}
	for k, v := range fields {
		body[k] = v
	}
	return decode[voucher](t, call(t, http.StatusCreated, http.MethodPost, path, token, body))
}

func withVoucher(s space, from, to int, code string) map[string]string {
	b := bookingBody(s, from, to)
	b["voucher_code"] = code
	return b
}

func pay(t *testing.T, paymentURL, result string) {
	t.Helper()
	res, err := http.PostForm(paymentURL, url.Values{"result": {result}, "method": {"QRIS"}})
	require.NoError(t, err)
	res.Body.Close()
}

// download mengembalikan isi file lewat gateway.
func download(t *testing.T, want int, path, token string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1"+path, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-PIN-Token", pinFor(token))
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, want, res.StatusCode, "%s: %.200s", path, body)
	return string(body)
}

func TestVoucherSampaiLaporan(t *testing.T) {
	admin, owner, other, customer := superadmin(t), register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	platform := newVoucher(t, "/admin/vouchers", admin.Token, map[string]any{"code": "platform20"})
	own := newVoucher(t, "/owner/vouchers", owner.Token, map[string]any{"code": "OWNER20", "space_id": s.ID})
	assert.Equal(t, "PLATFORM20", platform.Code)

	calculate := func(want int, code string) envelope {
		return call(t, want, http.MethodPost, "/bookings/calculate", "", withVoucher(s, 9, 11, code))
	}
	assert.Equal(t, price{Subtotal: 200_000, AdminFee: 5000, Tax: 22_000, Total: 227_000}, decode[price](t, calculate(200, "")))
	assert.Equal(t, "VOUCHER_INVALID", calculate(422, "platform20").code(), "owner belum mengaktifkannya")
	assert.Equal(t, "VOUCHER_INVALID", calculate(422, "TIDAKADA").code())
	call(t, 200, http.MethodPut, "/owner/vouchers/platform/"+platform.ID, owner.Token, nil)
	call(t, 200, http.MethodPut, "/owner/vouchers/platform/"+platform.ID, owner.Token, nil)
	call(t, 404, http.MethodPut, "/owner/vouchers/platform/"+own.ID, other.Token, nil)
	for _, v := range get[[]voucher](t, "/owner/vouchers/platform", owner.Token) {
		assert.Equal(t, v.ID == platform.ID, v.Activated)
	}
	want := price{Subtotal: 200_000, Discount: 40_000, AdminFee: 5000, Tax: 17_600, Total: 182_600, Code: "PLATFORM20"}
	quoted := calculate(200, " platform20 ")
	assert.Equal(t, want, decode[price](t, quoted))
	assert.NotContains(t, string(quoted.Data), "commission")
	valid := call(t, 200, http.MethodPost, "/vouchers/validate", customer.Token, map[string]any{"code": "owner20", "space_id": s.ID, "subtotal_amount": 50_000})
	assert.Contains(t, string(valid.Data), `"discount_amount":10000`)

	// Voucher platform, voucher owner, dan tanpa voucher, masing-masing 2 jam.
	ids := map[string]string{}
	for i, code := range []string{"platform20", "owner20", ""} {
		b := decode[created](t, call(t, 201, http.MethodPost, "/bookings", customer.Token, withVoucher(s, 9+2*i, 11+2*i, code)))
		call(t, 409, http.MethodGet, "/bookings/"+b.Booking.ID+"/receipt", customer.Token, nil)
		pay(t, b.PaymentURL, "success")
		ids[code] = b.Booking.ID
	}
	mine := map[string]price{}
	for _, b := range get[[]struct {
		ID string `json:"id"`
		price
	}](t, "/bookings/me", customer.Token) {
		mine[b.ID] = b.price
	}
	assert.Regexp(t, `^INV-ID-\d{6}-\d{4}$`, mine[ids["platform20"]].Invoice)
	assert.NotEqual(t, mine[ids["platform20"]].Invoice, mine[ids["owner20"]].Invoice)
	assert.Equal(t, mine[ids["owner20"]].Total, mine[ids["platform20"]].Total)

	r := get[report](t, "/owner/reports/finance", owner.Token)
	require.Len(t, r.Rows, 3)
	net := map[string]int64{}
	for _, x := range r.Rows {
		net[x.ID] = x.Net
		assert.Equal(t, 25.0, x.Rate)
	}
	assert.EqualValues(t, 150_000, net[ids[""]])
	assert.EqualValues(t, 150_000, net[ids["platform20"]], "subsidi platform tidak mengurangi pendapatan owner")
	assert.EqualValues(t, 120_000, net[ids["owner20"]])
	total := r.Totals[0]
	assert.Equal(t, []int64{600_000, 40_000, 40_000, 140_000, 420_000, 15_000, 57_200},
		[]int64{total.Subtotal, total.Subsidy, total.Owner, total.Commission, total.Net, total.AdminFee, total.Tax})
	assert.EqualValues(t, 560_000, r.Tiers[0].Revenue)
	assert.Empty(t, get[report](t, "/owner/reports/finance", other.Token).Rows, "owner lain tidak melihat transaksi ini")

	// File: hanya penyewa dan admin yang bisa mengunduh receipt.
	receipt := "/bookings/" + ids["owner20"] + "/receipt?lang=ar"
	assert.True(t, strings.HasPrefix(download(t, 200, receipt, customer.Token), "%PDF-"))
	assert.True(t, strings.HasPrefix(download(t, 200, receipt, admin.Token), "%PDF-"))
	download(t, 404, receipt, owner.Token)
	download(t, 404, receipt, register(t, "RENTER").Token)
	csv := download(t, 200, "/owner/reports/finance?format=csv&lang=id", owner.Token)
	assert.Contains(t, csv, mine[ids["owner20"]].Invoice)
	assert.Contains(t, csv, "TOTAL,,,600000,0,40000,,140000,0,420000,57200,IDR")
	assert.Contains(t, download(t, 200, "/admin/reports/finance?format=csv", admin.Token), mine[ids["owner20"]].Invoice)
	assert.True(t, strings.HasPrefix(download(t, 200, "/admin/reports/finance?format=pdf", admin.Token), "%PDF-"))
	download(t, 404, "/admin/reports/finance?format=csv", owner.Token)

	// Harga sewa yang di-refund keluar dari total dan kuotanya kembali, tetapi barisnya dan biaya adminnya tetap ada.
	c := decode[cancellation](t, call(t, 201, http.MethodPost, "/bookings/"+ids["platform20"]+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
	call(t, 200, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, map[string]string{"action": "approve"})
	r = get[report](t, "/owner/reports/finance", owner.Token)
	assert.Len(t, r.Rows, 3)
	assert.Equal(t, []int64{400_000, 177_600, 15_000}, []int64{r.Totals[0].Subtotal, r.Totals[0].Refunded, r.Totals[0].AdminFee})
	assert.Zero(t, usedCount(t, "/admin/vouchers", admin.Token, platform.ID))

	// Voucher yang sudah dipakai boleh dihapus; booking-nya tetap menyimpan kodenya.
	call(t, 404, http.MethodDelete, "/owner/vouchers/"+own.ID, other.Token, nil)
	call(t, 200, http.MethodDelete, "/owner/vouchers/"+own.ID, owner.Token, nil)
	download(t, 200, receipt, customer.Token)
	call(t, 409, http.MethodPost, "/owner/vouchers", owner.Token, map[string]any{"code": "platform20", "name": "x", "discount_percent": 5})
}

func usedCount(t *testing.T, path, token, id string) int {
	t.Helper()
	for _, v := range get[[]voucher](t, path, token) {
		if v.ID == id {
			return v.Used
		}
	}
	require.Fail(t, "voucher tidak ada", id)
	return 0
}

// Dua belas customer berebut voucher berkuota tiga, di jam yang berbeda supaya yang diuji hanya kuotanya.
func TestKuotaVoucherTidakTerlampaui(t *testing.T) {
	owner := register(t, "PROVIDER")
	s, second := newSpace(t, owner, 0), newSpace(t, owner, 0)
	v := newVoucher(t, "/owner/vouchers", owner.Token, map[string]any{"code": "REBUTAN", "usage_limit": 3})
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes, urls := map[string]int{}, []string{}
	rivals := make([]account, 12) // Satu customer hanya boleh menahan tiga booking.
	for i := range rivals {
		rivals[i] = register(t, "RENTER")
	}
	for i, customer := range rivals {
		wg.Go(func() {
			target := s
			if i%2 == 1 {
				target = second
			}
			status, e, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings", customer.Token, withVoucher(target, 9+i/2, 10+i/2, "REBUTAN"))
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			codes[e.code()]++
			if status == http.StatusCreated {
				urls = append(urls, decode[created](t, e).PaymentURL)
			}
		})
	}
	wg.Wait()
	assert.Equal(t, map[string]int{"": 3, "VOUCHER_USED_UP": 9}, codes)
	assert.Equal(t, 3, usedCount(t, "/owner/vouchers", owner.Token, v.ID))
	pay(t, urls[0], "failure")
	assert.Equal(t, 2, usedCount(t, "/owner/vouchers", owner.Token, v.ID), "pembayaran gagal mengembalikan kuota")
}

func TestKomisiTurunSaatPendapatanNaik(t *testing.T) {
	admin, owner, customer := superadmin(t), register(t, "PROVIDER"), register(t, "RENTER")
	before := get[[]map[string]any](t, "/admin/commission-tiers", admin.Token)
	require.Len(t, before, 20, "mode global: empat tier untuk tiap mata uang")
	s := newSpace(t, owner, 0, map[string]any{"price_per_hour": 10_000_000})
	for i, want := range []float64{25, 20, 15, 10} {
		// Pendapatan berjalan: 0, 10 juta, 50 juta, 110 juta.
		hours := []int{1, 4, 6, 1}[i]
		from := []int{9, 10, 14, 20}[i]
		id := confirmedBooking(t, customer, s, from, from+hours)
		for _, x := range get[report](t, "/owner/reports/finance", owner.Token).Rows {
			if x.ID == id {
				assert.Equal(t, want, x.Rate, "booking ke-%d", i+1)
			}
		}
	}
	assert.Nil(t, get[report](t, "/owner/reports/finance", owner.Token).Tiers[0].Next)

	tiers := map[string]any{"currency": "JPY", "tiers": []map[string]any{{"min_monthly_revenue": 0, "commission_rate": 22.5}, {"min_monthly_revenue": 1000, "commission_rate": 10}}}
	saved := decode[[]map[string]any](t, call(t, 200, http.MethodPut, "/admin/commission-tiers", admin.Token, tiers))
	assert.Len(t, saved, 18)
	call(t, 404, http.MethodPut, "/admin/commission-tiers", owner.Token, tiers)
}
