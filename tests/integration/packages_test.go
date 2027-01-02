//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type purchase struct {
	ID     string `json:"id"`
	Used   int    `json:"hours_used"`
	Total  int64  `json:"total"`
	Status string `json:"status"`
	URL    string `json:"payment_url"`
}

func TestPaketJam(t *testing.T) {
	owner, customer, other := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{"cancel_free_days_before": 1})

	pkg := decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/owner/packages", owner.Token, map[string]any{
		"space_id": s.ID, "name": "Paket 10 jam", "hours": 10, "price": 800_000, "valid_days": 30,
	}))
	require.Len(t, get[[]struct{ ID string }](t, "/packages/space/"+s.ID, ""), 1)

	bought := decode[purchase](t, call(t, http.StatusCreated, http.MethodPost, "/packages/"+pkg.ID+"/buy", customer.Token, map[string]any{"payment_method": "qris"}))
	assert.Equal(t, int64(800_000*111/100+5000), bought.Total, "pajak dan biaya admin sekali di awal")
	use := func(from, to int) map[string]any {
		body := map[string]any{"package_id": bought.ID}
		for k, v := range bookingBody(s, from, to) {
			body[k] = v
		}
		return body
	}
	assert.Equal(t, "PACKAGE_HOURS", call(t, 422, http.MethodPost, "/bookings", customer.Token, use(9, 11)).code(), "belum dibayar")
	pay(t, bought.URL, "success")

	mineNow := func() purchase { return get[[]purchase](t, "/packages/mine", customer.Token)[0] }
	require.Equal(t, "ACTIVE", mineNow().Status)
	assert.Equal(t, "PACKAGE_HOURS", call(t, 422, http.MethodPost, "/bookings", other.Token, use(9, 11)).code(), "paket orang lain")

	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, use(9, 11)))
	assert.Equal(t, "CONFIRMED", b.Booking.Status)
	assert.Equal(t, int64(160_000*111/100), b.Booking.TotalPrice)
	assert.Equal(t, 2, mineNow().Used)

	// Tambah satu jam dari paket, lalu satu jam dengan harga normal.
	extend := "/bookings/" + b.Booking.ID + "/extend"
	call(t, http.StatusOK, http.MethodPost, extend, customer.Token, map[string]any{"hours": 1, "package_id": bought.ID})
	assert.Equal(t, 3, mineNow().Used)
	paid := decode[struct {
		Charge struct {
			URL string `json:"payment_url"`
		} `json:"charge"`
	}](t, call(t, http.StatusOK, http.MethodPost, extend, customer.Token, map[string]any{"hours": 1, "payment_method": "qris"}))
	before := mine(t, customer, b.Booking.ID)
	pay(t, paid.Charge.URL, "success")
	after := mine(t, customer, b.Booking.ID)
	assert.True(t, after.End.Equal(before.End.Add(3600e9)), "bertambah sesudah lunas")

	// Dua tagihan tambah jam untuk jadwal yang sama: yang pertama dibayar membatalkan yang lain, sehingga uang kedua kembali.
	type extended struct {
		Charge struct {
			Total int64
			URL   string `json:"payment_url"`
		} `json:"charge"`
	}
	quoted := decode[struct{ Total int64 }](t, call(t, http.StatusOK, http.MethodPost, extend+"/calculate", customer.Token, map[string]any{"hours": 2, "payment_method": "qris"}))
	two := decode[extended](t, call(t, http.StatusOK, http.MethodPost, extend, customer.Token, map[string]any{"hours": 2, "payment_method": "qris"}))
	assert.Equal(t, quoted.Total, two.Charge.Total, "harga yang ditampilkan sama dengan yang ditagih")
	one := decode[extended](t, call(t, http.StatusOK, http.MethodPost, extend, customer.Token, map[string]any{"hours": 1, "payment_method": "qris"}))
	pay(t, two.Charge.URL, "success")
	longer := mine(t, customer, b.Booking.ID)
	require.True(t, longer.End.Equal(after.End.Add(2*3600e9)))
	pay(t, one.Charge.URL, "success")
	final := mine(t, customer, b.Booking.ID)
	assert.True(t, final.End.Equal(longer.End), "tagihan lama tidak memundurkan jam selesai")
	assert.Equal(t, longer.Total, final.Total, "uang yang tidak terpakai tidak masuk ke booking")
	after = final

	// Dibatalkan customer: jam paket kembali, hanya bagian yang dibayar uang yang di-refund.
	money := after.Total - 3*(160_000*111/100)/2
	require.NotNil(t, after.Quote)
	assert.Equal(t, money, after.Quote.Refund)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+b.Booking.ID+"/cancel", customer.Token, map[string]any{"reason": "ganti rencana"})
	assert.Equal(t, 0, mineNow().Used)
}
