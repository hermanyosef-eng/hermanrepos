//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type eventView struct {
	ID, Slug, Title, Status string
	Start                   string `json:"start"`
}

type eventList struct {
	Events []eventView `json:"events"`
}

func TestEvent(t *testing.T) {
	admin := superadmin(t)
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{})
	slot := bookingBody(s, 9, 11)
	day := slot["start_time"][:10]
	body := map[string]any{
		"title": "Malam Akustik " + s.ID[:8], "description": strings.Repeat("Acara musik akustik. ", 3), "city": "Bandung",
		"space_id": slot["space_id"], "room_id": slot["room_id"], "start": day + "T09:00", "end": day + "T11:00",
	}
	call(t, http.StatusForbidden, http.MethodPost, "/owner/events", customer.Token, body)
	made := decode[eventView](t, call(t, http.StatusCreated, http.MethodPost, "/owner/events", owner.Token, body))
	assert.Equal(t, "PENDING", made.Status)
	call(t, http.StatusNotFound, http.MethodGet, "/events/"+made.Slug, "", nil) // belum tayang
	call(t, http.StatusNotFound, http.MethodPost, "/admin/events/"+made.ID+"/approve", owner.Token, nil)

	call(t, http.StatusOK, http.MethodPost, "/admin/events/"+made.ID+"/approve", admin.Token, nil)
	assert.Equal(t, "EVENT_CLOSED", call(t, http.StatusConflict, http.MethodPost, "/admin/events/"+made.ID+"/approve", admin.Token, nil).code())
	assert.Equal(t, made.Title, get[eventView](t, "/events/"+made.Slug, "").Title)
	// Ruangannya terkunci, dan yang sudah tayang tidak bisa dihapus.
	call(t, http.StatusConflict, http.MethodPost, "/bookings", customer.Token, slot)
	assert.Equal(t, "EVENT_CLOSED", call(t, http.StatusConflict, http.MethodDelete, "/owner/events/"+made.ID, owner.Token, nil).code())
	assert.Equal(t, "EVENT_OVERLAP", call(t, http.StatusConflict, http.MethodPost, "/owner/events", owner.Token, body).code())

	// Event admin di luar space langsung tayang; yang disematkan di urutan pertama.
	later := time.Now().AddDate(0, 2, 0).Format("2006-01-02")
	free := decode[eventView](t, call(t, http.StatusCreated, http.MethodPost, "/admin/events", admin.Token, map[string]any{
		"title": "Pasar Kreatif " + s.ID[:8], "description": strings.Repeat("Bazar karya lokal. ", 3), "city": "Jakarta", "venue": "Taman Kota Blok C",
		"start": later + "T10:00", "end": later + "T18:00",
	}))
	assert.Equal(t, "PUBLISHED", free.Status)
	call(t, http.StatusOK, http.MethodPut, "/admin/events/"+free.ID+"/pin", admin.Token, map[string]bool{"pinned": true})
	list := get[eventList](t, "/events", "").Events
	require.NotEmpty(t, list)
	assert.Equal(t, free.ID, list[0].ID)
	call(t, http.StatusOK, http.MethodPut, "/admin/events/"+free.ID+"/pin", admin.Token, map[string]bool{"pinned": false})
}
