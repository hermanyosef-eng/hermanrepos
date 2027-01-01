//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type taxView struct {
	Balances []struct {
		Currency                                    string
		Collected, Returned, Remitted, Outstanding int64
	}
}

func TestSaldoPajak(t *testing.T) {
	admin := superadmin(t)
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{"cancel_free_days_before": 1})
	idr := func() (collected, returned, outstanding int64) {
		for _, b := range get[taxView](t, "/admin/tax", admin.Token).Balances {
			if b.Currency == "IDR" {
				return b.Collected, b.Returned, b.Outstanding
			}
		}
		return 0, 0, 0
	}
	collected, returned, _ := idr()

	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 9, 11)))
	pay(t, b.PaymentURL, "success")
	now, _, _ := idr()
	tax := now - collected
	require.Positive(t, tax)

	// Paket: pajaknya sekali saat dibeli, memakai jamnya tidak menambah apa pun.
	pkg := decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/owner/packages", owner.Token, map[string]any{
		"space_id": s.ID, "name": "Paket 5 jam", "hours": 5, "price": 400_000, "valid_days": 30,
	}))
	bought := decode[purchase](t, call(t, http.StatusCreated, http.MethodPost, "/packages/"+pkg.ID+"/buy", customer.Token, map[string]any{"payment_method": "qris"}))
	pay(t, bought.URL, "success")
	afterPackage, _, _ := idr()
	assert.Equal(t, int64(44_000), afterPackage-now)
	body := map[string]any{"package_id": bought.ID}
	for k, v := range bookingBody(s, 13, 15) {
		body[k] = v
	}
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, body)
	used, _, _ := idr()
	assert.Equal(t, afterPackage, used)

	call(t, http.StatusOK, http.MethodPost, "/bookings/"+b.Booking.ID+"/cancel", customer.Token, map[string]any{"reason": "batal"})
	_, back, outstanding := idr()
	assert.Equal(t, tax, back-returned, "pajak booking batal dikembalikan")

	month := time.Now().Format("2006-01")
	remit := func(status int, amount int64, ref string) envelope {
		return call(t, status, http.MethodPost, "/admin/tax/remittances", admin.Token, map[string]any{
			"currency": "IDR", "period": month, "amount": amount, "paid_on": time.Now().AddDate(0, 0, -1).Format(time.DateOnly), "reference": ref,
		})
	}
	assert.Equal(t, "TAX_AMOUNT", remit(422, outstanding+1, "NTPN-"+s.ID[:8]).code())
	remit(http.StatusCreated, 10_000, "NTPN-"+s.ID[:8])
	assert.Equal(t, "TAX_REFERENCE", remit(409, 10_000, "NTPN-"+s.ID[:8]).code())
	_, _, left := idr()
	assert.Equal(t, outstanding-10_000, left)
	call(t, http.StatusNotFound, http.MethodGet, "/admin/tax", owner.Token, nil)
}

func TestPPNMati(t *testing.T) {
	admin := superadmin(t)
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{})
	set := func(on bool) {
		call(t, http.StatusOK, http.MethodPut, "/admin/tax/ppn", admin.Token, map[string]bool{"enabled": on})
	}
	set(false)
	defer set(true)
	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 9, 11)))
	assert.Equal(t, int64(200_000+5_000), b.Booking.TotalPrice, "tanpa PPN")
}
