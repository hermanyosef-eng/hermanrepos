package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

var booking = models.Booking{ID: "b1", SpaceID: "s1", SpaceTitle: "Ruang", RenterID: "cust", Status: models.StatusConfirmed}

func TestRequestCancel(t *testing.T) {
	for _, tc := range []struct {
		name     string
		actor    Actor
		inactive string
		status   string
		event    string
		notified string
	}{
		{"customer, owner aktif", Actor{"cust", models.RoleCustomer}, "", models.CancelPendingOwner, events.NotificationSend, "owner"},
		{"owner, customer aktif", Actor{"owner", models.RoleSpaceowner}, "", models.CancelPendingCustomer, events.NotificationSend, "cust"},
		{"customer, owner nonaktif", Actor{"cust", models.RoleCustomer}, "owner", models.CancelPendingAdmin, events.CancellationRequiresAdmin, ""},
		{"owner, customer nonaktif", Actor{"owner", models.RoleSpaceowner}, "cust", models.CancelPendingAdmin, events.CancellationRequiresAdmin, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, b := newService(t, world{inactive: map[string]bool{tc.inactive: true}})
			store.On("ByID", "b1").Return(booking, nil)
			store.On("RequestCancellation", mock.Anything).Return(nil)
			c, err := s.RequestCancel(t.Context(), tc.actor, "b1", "Jadwal berubah")
			require.NoError(t, err)
			assert.Equal(t, tc.status, c.Status)

			e := b.next(t)
			assert.Equal(t, tc.event, e.event)
			if tc.notified != "" {
				assert.Equal(t, tc.notified, e.data.(events.Notification).UserID)
			} else {
				assert.Equal(t, events.Cancellation{ID: "c1", BookingID: "b1", SpaceTitle: "Ruang", Reason: "Jadwal berubah"}, e.data)
			}
		})
	}
	t.Run("orang lain tidak tahu booking itu ada", func(t *testing.T) {
		s, store, b := newService(t, world{})
		store.On("ByID", "b1").Return(booking, nil)
		_, err := s.RequestCancel(t.Context(), Actor{"orang", models.RoleCustomer}, "b1", "Jadwal berubah")
		assert.ErrorIs(t, err, repository.ErrNotFound)
		b.none(t)
	})
	t.Run("permintaan kedua", func(t *testing.T) {
		s, store, b := newService(t, world{})
		store.On("ByID", "b1").Return(booking, nil)
		store.On("RequestCancellation", mock.Anything).Return(repository.ErrPending)
		_, err := s.RequestCancel(t.Context(), Actor{"cust", models.RoleCustomer}, "b1", "Jadwal berubah")
		assert.ErrorIs(t, err, repository.ErrPending)
		b.none(t)
	})
}

func TestRespond(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		actor        Actor
		responder    string // kosong berarti ditolak dengan want
		want         error
		notified     []string
	}{
		{"owner menyetujui", models.CancelPendingOwner, Actor{"owner", models.RoleSpaceowner}, models.RoleSpaceowner, nil, []string{"cust"}},
		{"customer menyetujui", models.CancelPendingCustomer, Actor{"cust", models.RoleCustomer}, models.RoleCustomer, nil, []string{"owner"}},
		{"co_admin memutuskan", models.CancelPendingAdmin, Actor{"adm", "co_admin"}, "admin", nil, []string{"cust", "owner"}},
		{"customer menyetujui permintaannya sendiri", models.CancelPendingOwner, Actor{"cust", models.RoleCustomer}, "", ErrNotYourTurn, nil},
		{"owner menjawab yang sudah ke admin", models.CancelPendingAdmin, Actor{"owner", models.RoleSpaceowner}, "", ErrNotYourTurn, nil},
		{"admin mendahului owner", models.CancelPendingOwner, Actor{"adm", "superadmin"}, "", ErrNotYourTurn, nil},
		{"sudah diputuskan", models.CancelApproved, Actor{"owner", models.RoleSpaceowner}, "", repository.ErrResolved, nil},
		{"orang lain", models.CancelPendingOwner, Actor{"orang", models.RoleCustomer}, "", repository.ErrNotFound, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, b := newService(t, world{})
			store.On("Cancellation", "c1").Return(models.CancellationDetail{
				Cancellation: models.Cancellation{ID: "c1", BookingID: "b1", Status: tc.status}, Booking: booking}, nil)
			if tc.responder != "" {
				store.On("Resolve", tc.responder, tc.actor.ID, true, "").Return(nil)
				store.On("MarkRefundCredited", "c1").Return(true, nil)
			}
			_, err := s.Respond(t.Context(), tc.actor, "c1", true, "")
			assert.ErrorIs(t, err, tc.want)
			var got []string
			refunds := 0
			if tc.responder != "" {
				refunds = 1
			}
			for range len(tc.notified) + refunds {
				if n, ok := b.next(t).data.(events.Notification); ok { // refund.credited diperiksa di refunds_test.go
					got = append(got, n.UserID)
				}
			}
			assert.ElementsMatch(t, tc.notified, got)
			b.none(t)
		})
	}
}

// Space bisa berpindah tangan setelah dibooking. Yang menjawab tetap pemilik saat booking dibuat, dan alasannya sampai ke customer.
func TestTolakPembatalanOlehPemilikLama(t *testing.T) {
	old := booking
	old.OwnerID = "lama"
	detail := models.CancellationDetail{Cancellation: models.Cancellation{ID: "c1", BookingID: "b1", Status: models.CancelPendingOwner}, Booking: old}
	s, store, b := newService(t, world{})
	store.On("Cancellation", "c1").Return(detail, nil)
	store.On("Resolve", models.RoleSpaceowner, "lama", false, "Studio sudah disiapkan").Return(nil)

	_, err := s.Respond(t.Context(), Actor{"owner", models.RoleSpaceowner}, "c1", false, "Studio sudah disiapkan")
	assert.ErrorIs(t, err, repository.ErrNotFound, "pemilik baru")
	_, err = s.Respond(t.Context(), Actor{"lama", models.RoleSpaceowner}, "c1", false, "Studio sudah disiapkan")
	require.NoError(t, err)
	n, ok := b.next(t).data.(events.Notification)
	require.True(t, ok)
	assert.Equal(t, "cust", n.UserID)
	assert.Contains(t, n.Body, "Alasan: Studio sudah disiapkan")
	b.none(t)
}

func TestUserDeactivated(t *testing.T) {
	s, store, b := newService(t, world{})
	store.On("EscalateFor", "owner").Return([]models.CancellationDetail{
		{Cancellation: models.Cancellation{ID: "c1", BookingID: "b1", Status: models.CancelPendingAdmin}, Booking: booking}}, nil)
	require.NoError(t, s.UserDeactivated(t.Context(), "owner"))
	assert.Equal(t, events.CancellationRequiresAdmin, b.next(t).event)
	b.none(t)
}
