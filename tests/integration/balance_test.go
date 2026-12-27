//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type money struct {
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

type balance struct {
	Balances     []money `json:"balances"`
	Transactions []struct {
		Type         string `json:"type"`
		Amount       int64  `json:"amount"`
		BookingID    string `json:"booking_id"`
		Description  string `json:"description"`
		BalanceAfter int64  `json:"balance_after"`
	} `json:"transactions"`
}

func TestRefundMasukSaldoCustomer(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	first, second, kept := confirmedBooking(t, customer, s, 10, 12), confirmedBooking(t, customer, s, 13, 16), confirmedBooking(t, customer, s, 17, 18)
	assert.Equal(t, balance{Balances: []money{}, Transactions: []struct {
		Type         string `json:"type"`
		Amount       int64  `json:"amount"`
		BookingID    string `json:"booking_id"`
		Description  string `json:"description"`
		BalanceAfter int64  `json:"balance_after"`
	}{}}, get[balance](t, "/users/me/balance", customer.Token), "saldo awal nol dan riwayatnya array kosong")

	cancel := func(id, action string) {
		c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
		call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, map[string]string{"action": action, "reason": "Studio sudah disiapkan"})
	}
	cancel(kept, "reject")
	assert.Empty(t, get[balance](t, "/users/me/balance", customer.Token).Balances, "pembatalan yang ditolak tidak mengubah saldo")
	cancel(first, "approve")
	cancel(second, "approve")

	b := get[balance](t, "/users/me/balance", customer.Token)
	assert.Equal(t, []money{{"IDR", refund(2) + refund(3)}}, b.Balances, "termasuk pajak, tanpa biaya admin")
	require.Len(t, b.Transactions, 2)
	for i, want := range []struct {
		id            string
		amount, after int64
	}{{second, refund(3), refund(2) + refund(3)}, {first, refund(2), refund(2)}} {
		x := b.Transactions[i]
		assert.Equal(t, "REFUND_CREDIT", x.Type)
		assert.Equal(t, want.id, x.BookingID)
		assert.Equal(t, want.amount, x.Amount)
		assert.Equal(t, want.after, x.BalanceAfter)
		assert.Equal(t, "Ruang Uji", x.Description)
	}
	waitNotification(t, customer, "refund.credited", "/my-balance")

	// Terpisah dari uang space owner.
	f := get[finance](t, "/owner/finance", owner.Token)
	assert.Equal(t, share(1), f.total("IDR").TotalRevenue)
	assert.Equal(t, refund(5), f.total("IDR").TotalRefunded)
	assert.Empty(t, get[balance](t, "/users/me/balance", owner.Token).Balances)

	call(t, http.StatusUnauthorized, http.MethodGet, "/users/me/balance", "", nil)
	status, _, err := send(http.MethodPost, authURL+"/internal/refunds", "", map[string]any{"user_id": customer.User.ID, "booking_id": kept, "amount": 1, "currency": "IDR", "description": "x"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, status, "refund tanpa tanda tangan ditolak")
	status, _, err = send(http.MethodPost, gatewayURL+"/internal/refunds", "", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, status, "tidak terekspos gateway")
}

// Space di Sydney dihargai, dibayar, dan di-refund dalam dolar, terpisah dari Rupiah milik orang yang sama.
func TestMataUangSpaceSydney(t *testing.T) {
	owner, australian, customer := register(t, "PROVIDER"), registerIn(t, "PROVIDER", "AU"), register(t, "RENTER")
	jakarta := newSpace(t, owner, 0)
	sydney := newSpace(t, australian, 0, map[string]any{"country": "AU", "province_state": "NSW", "regency_district": "Sydney",
		"postal_code": "2000", "price_per_hour": 90, "operating_hours": allDay()})
	detail := getFrom[struct{ Currency, Timezone string }](t, "AU", "/spaces/"+sydney.Slug)
	assert.Equal(t, "AUD", detail.Currency)
	assert.Equal(t, "Australia/Sydney", detail.Timezone, "diisi dari state-nya")

	inIDR, inAUD := confirmedBooking(t, customer, jakarta, 10, 11), confirmedBooking(t, customer, sydney, 13, 15)
	for _, b := range get[[]struct {
		ID, Currency, Timezone string
		Start                  string `json:"start_time"`
		Total                  int64  `json:"total_price"`
	}](t, "/bookings/me", customer.Token) {
		assert.True(t, strings.HasSuffix(b.Start, "Z"), "waktu dikirim dalam UTC: %s", b.Start)
		if b.ID == inAUD {
			assert.Equal(t, []any{"AUD", "Australia/Sydney", int64(180 + 2 + 18)}, []any{b.Currency, b.Timezone, b.Total})
		}
	}
	for id, owner := range map[string]account{inIDR: owner, inAUD: australian} {
		c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
		call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, map[string]string{"action": "approve"})
	}
	assert.ElementsMatch(t, []money{{"IDR", refund(1)}, {"AUD", 198}}, get[balance](t, "/users/me/balance", customer.Token).Balances)
	assert.EqualValues(t, 198, get[finance](t, "/owner/finance", australian.Token).total("AUD").TotalRefunded)
	assert.Equal(t, refund(1), get[finance](t, "/owner/finance", owner.Token).total("IDR").TotalRefunded)

	// 100 berarti Rp100 untuk pengunjung Indonesia, dan A$100 untuk pengunjung Australia.
	assert.Empty(t, get[[]space](t, "/spaces?max_price=100", ""))
	assert.NotEmpty(t, getFrom[[]space](t, "AU", "/spaces?max_price=100"))
	assert.NotEmpty(t, getFrom[[]space](t, "AU", "/spaces?max_price=100&city=sydney"))
}

func allDay() (hours []map[string]any) {
	for d := range 7 {
		hours = append(hours, map[string]any{"day_of_week": d, "open_time": "00:00", "close_time": "24:00"})
	}
	return hours
}
