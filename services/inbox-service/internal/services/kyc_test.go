package services

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/inbox-service/internal/events"
	"lockinspace/inbox-service/internal/models"
)

func TestNotifikasiKYC(t *testing.T) {
	s, _, _, _ := newInbox(t, nil)
	notify := func(eventType string, k events.KYC) []models.Notification {
		raw, err := json.Marshal(k)
		require.NoError(t, err)
		list, err := s.notificationsFor(t.Context(), events.Event{Type: eventType, Data: raw})
		require.NoError(t, err)
		return list
	}
	assert.Len(t, notify(events.KYCSubmitted, events.KYC{UserID: "cust", UserRole: models.RoleCustomer}), 2, "semua admin")
	list := notify(events.KYCSubmitted, events.KYC{UserID: "co", UserRole: models.RoleCoAdmin})
	require.Len(t, list, 1, "pengajuan co_admin hanya untuk superadmin")
	assert.Equal(t, "super", list[0].UserID)

	list = notify(events.KYCReviewed, events.KYC{UserID: "owner", UserRole: models.RoleCustomer, Status: models.KYCRejected, Reason: "Foto buram"})
	assert.Equal(t, "Foto buram", list[0].Body)
	assert.Equal(t, "/owner/onboarding", list[0].LinkURL)
}

// Notifikasi dari talent dan komunitas disimpan apa adanya, termasuk tipenya.
func TestNotifikasiSiapPakai(t *testing.T) {
	s, store, _, _ := newInbox(t, nil)
	want := []models.Notification{{UserID: "cust", Type: "talent", Title: "Judul", Body: "Isi", LinkURL: "/talent"}}
	store.On("SaveNotifications", "e1", want).Return(nil)
	raw, err := json.Marshal(events.InApp{Items: []events.InAppItem{{UserID: "cust", Type: "talent", Title: "Judul", Body: "Isi", LinkURL: "/talent"}}})
	require.NoError(t, err)
	require.NoError(t, s.HandleEvent(t.Context(), events.Event{ID: "e1", Type: events.NotificationInApp, Data: raw}))
}
