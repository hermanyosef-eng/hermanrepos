//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type balance struct {
	Balance      int64 `json:"balance"`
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
	assert.Equal(t, balance{Transactions: []struct {
		Type         string `json:"type"`
		Amount       int64  `json:"amount"`
		BookingID    string `json:"booking_id"`
		Description  string `json:"description"`
		BalanceAfter int64  `json:"balance_after"`
	}{}}, get[balance](t, "/users/me/balance", customer.Token), "saldo awal nol dan riwayatnya array kosong")

	cancel := func(id, action string) {
		c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, map[string]string{"reason": "Jadwal berubah"}))
		call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, map[string]string{"action": action})
	}
	cancel(kept, "reject")
	assert.Zero(t, get[balance](t, "/users/me/balance", customer.Token).Balance, "pembatalan yang ditolak tidak mengubah saldo")
	cancel(first, "approve")
	cancel(second, "approve")

	b := get[balance](t, "/users/me/balance", customer.Token)
	assert.Equal(t, int64(5*pricePerHour), b.Balance)
	require.Len(t, b.Transactions, 2)
	for i, want := range []struct {
		id            string
		amount, after int64
	}{{second, 3 * pricePerHour, 5 * pricePerHour}, {first, 2 * pricePerHour, 2 * pricePerHour}} {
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
	assert.Equal(t, int64(1*pricePerHour), f.TotalRevenue)
	assert.Equal(t, int64(5*pricePerHour), f.TotalRefunded)
	assert.Zero(t, get[balance](t, "/users/me/balance", owner.Token).Balance)

	call(t, http.StatusUnauthorized, http.MethodGet, "/users/me/balance", "", nil)
	status, _, err := send(http.MethodPost, authURL+"/internal/refunds", "", map[string]any{"user_id": customer.User.ID, "booking_id": kept, "amount": 1, "description": "x"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, status, "refund tanpa tanda tangan ditolak")
	status, _, err = send(http.MethodPost, gatewayURL+"/internal/refunds", "", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, status, "tidak terekspos gateway")
}
