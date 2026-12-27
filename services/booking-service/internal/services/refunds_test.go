package services

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
)

// ledger meniru auth-service: saldo per user, satu refund per booking, dan hanya menerima request bertanda tangan.
type ledger struct {
	mu       sync.Mutex
	down     bool
	balance  map[string]int64
	refunded map[string]bool
}

func newLedger() *ledger { return &ledger{balance: map[string]int64{}, refunded: map[string]bool{}} }

func (l *ledger) receive(body []byte, signature string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	var in struct {
		UserID    string `json:"user_id"`
		BookingID string `json:"booking_id"`
		Amount    int64  `json:"amount"`
	}
	switch {
	case l.down:
		return http.StatusServiceUnavailable
	case !payment.VerifySignature("rahasia-internal", body, signature):
		return http.StatusUnauthorized
	case json.Unmarshal(body, &in) != nil:
		return http.StatusBadRequest
	}
	if !l.refunded[in.BookingID] {
		l.refunded[in.BookingID] = true
		l.balance[in.UserID] += in.Amount
	}
	return http.StatusOK
}

func paid(id string, price int64) models.Booking {
	b := booking
	b.ID, b.TotalPrice = id, price
	return b
}

func pendingOwner(id string, b models.Booking) models.CancellationDetail {
	return models.CancellationDetail{Cancellation: models.Cancellation{ID: id, BookingID: b.ID, Status: models.CancelPendingOwner}, Booking: b}
}

var spaceOwner = Actor{"owner", models.RoleSpaceowner}

func TestRefundDisetujuiMenambahSaldoCustomerSaja(t *testing.T) {
	l := newLedger()
	s, store, b := newService(t, world{refund: l.receive})
	for _, x := range []struct {
		id, booking string
		price       int64
	}{{"c1", "b1", 160_000}, {"c2", "b2", 75_500}} {
		store.On("Cancellation", x.id).Return(pendingOwner(x.id, paid(x.booking, x.price)), nil)
		store.On("MarkRefundCredited", x.id).Return(true, nil)
		store.On("Resolve", models.RoleSpaceowner, "owner", true, "").Return(nil)
		_, err := s.Respond(t.Context(), spaceOwner, x.id, true, "")
		require.NoError(t, err)
		var refund any
		for range 2 { // email persetujuan dan event refund, urutannya bebas
			if e := b.next(t); e.event == events.RefundCredited {
				refund = e.data
			}
		}
		assert.Equal(t, events.Refund{UserID: "cust", BookingID: x.booking, SpaceTitle: "Ruang", Amount: x.price}, refund)
	}
	// Owner tidak punya baris sama sekali: pendapatannya dihitung dari bookings, bukan dari saldo ini.
	assert.Equal(t, map[string]int64{"cust": 235_500}, l.balance)
}

func TestPembatalanDitolakTidakMenambahSaldo(t *testing.T) {
	l := newLedger()
	s, store, b := newService(t, world{refund: l.receive})
	store.On("Cancellation", "c1").Return(pendingOwner("c1", paid("b1", 160_000)), nil)
	store.On("Resolve", models.RoleSpaceowner, "owner", false, "Sudah disiapkan").Return(nil)
	_, err := s.Respond(t.Context(), spaceOwner, "c1", false, "Sudah disiapkan")
	require.NoError(t, err)
	assert.Equal(t, events.NotificationSend, b.next(t).event)
	b.none(t)
	assert.Empty(t, l.balance)
}

func TestRefundDiulangSaatAuthServiceMati(t *testing.T) {
	l := newLedger()
	l.down = true
	s, store, b := newService(t, world{refund: l.receive})
	store.On("Cancellation", "c1").Return(pendingOwner("c1", paid("b1", 160_000)), nil)
	store.On("Resolve", models.RoleSpaceowner, "owner", true, "").Return(nil)
	_, err := s.Respond(t.Context(), spaceOwner, "c1", true, "")
	require.NoError(t, err, "pembatalan tetap berlaku walau saldo belum bertambah")
	assert.Equal(t, events.NotificationSend, b.next(t).event)
	b.none(t)
	assert.Empty(t, l.balance)

	l.down = false
	store.On("UncreditedRefunds").Return([]models.Refund{{CancellationID: "c1", UserID: "cust", BookingID: "b1", Amount: 160_000, SpaceTitle: "Ruang"}}, nil)
	store.On("MarkRefundCredited", "c1").Return(true, nil).Once()
	s.CreditPendingRefunds(t.Context())
	assert.Equal(t, events.RefundCredited, b.next(t).event)

	// Diproses dua kali, misalnya service mati sebelum sempat menandai: saldo dan notifikasi tidak dobel.
	store.On("MarkRefundCredited", "c1").Return(false, nil).Once()
	s.CreditPendingRefunds(t.Context())
	b.none(t)
	assert.Equal(t, map[string]int64{"cust": 160_000}, l.balance)
}
