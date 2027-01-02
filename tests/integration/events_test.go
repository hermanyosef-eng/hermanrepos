//go:build integration

package integration

import (
	"mime/multipart"
	"encoding/json"
	"bytes"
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
	owner, customer := verifiedOwner(t), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{})
	slot := bookingBody(s, 9, 11)
	day := slot["start_time"][:10]
	body := map[string]any{
		"title": "Malam Akustik " + s.ID[:8], "description": strings.Repeat("Acara musik akustik. ", 3), "city": "Bandung",
		"space_id": slot["space_id"], "room_id": slot["room_id"], "start": day + "T09:00", "end": day + "T11:00",
		"latitude": -6.2607, "longitude": 106.8137,
	}
	call(t, http.StatusForbidden, http.MethodPost, "/owner/events", customer.Token, body)
	call(t, http.StatusBadRequest, http.MethodPost, "/owner/events", owner.Token, body) // tanpa dokumen
	status, sent := sendEvent(t, owner.Token, body, "%PDF-1.4 proposal")
	require.Equal(t, http.StatusCreated, status)
	made := decode[eventView](t, sent)
	assert.Equal(t, "PENDING", made.Status)
	call(t, http.StatusNotFound, http.MethodGet, "/events/"+made.Slug, "", nil) // belum tayang
	call(t, http.StatusNotFound, http.MethodPost, "/admin/events/"+made.ID+"/approve", owner.Token, nil)

	call(t, http.StatusOK, http.MethodPost, "/admin/events/"+made.ID+"/approve", admin.Token, nil)
	assert.Equal(t, "EVENT_CLOSED", call(t, http.StatusConflict, http.MethodPost, "/admin/events/"+made.ID+"/approve", admin.Token, nil).code())
	assert.Equal(t, made.Title, get[eventView](t, "/events/"+made.Slug, "").Title)
	assert.Equal(t, -6.2607, get[struct{ Latitude float64 }](t, "/events/"+made.Slug, "").Latitude)
	// Ruangannya terkunci, dan yang sudah tayang tidak bisa dihapus.
	call(t, http.StatusConflict, http.MethodPost, "/bookings", customer.Token, slot)
	assert.Equal(t, "EVENT_CLOSED", call(t, http.StatusConflict, http.MethodDelete, "/owner/events/"+made.ID, owner.Token, nil).code())
	status, again := sendEvent(t, owner.Token, body, "%PDF-1.4 proposal")
	assert.Equal(t, []any{http.StatusConflict, "EVENT_OVERLAP"}, []any{status, again.code()})

	// Dokumen hanya untuk penyelenggara dan admin; halaman publik tidak menyebutnya.
	listed := get[[]struct {
		ID         string
		Commission int `json:"commission_pct"`
		Documents  []struct{ File, Name string }
	}](t, "/owner/events", owner.Token)
	require.Len(t, listed, 1)
	require.Len(t, listed[0].Documents, 1)
	assert.Equal(t, 20, listed[0].Commission)
	doc := "/events/" + made.ID + "/documents/" + listed[0].Documents[0].File
	assert.Equal(t, "%PDF-1.4 proposal", download(t, http.StatusOK, "/owner"+doc, owner.Token))
	download(t, http.StatusOK, "/admin"+doc, admin.Token)
	download(t, http.StatusNotFound, "/owner"+doc, register(t, "PROVIDER").Token)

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

// sendEvent mengajukan event sebagai multipart, dengan satu dokumen pendukung.
func sendEvent(t *testing.T, token string, body map[string]any, document string) (int, envelope) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	require.NoError(t, w.WriteField("event", string(raw)))
	part, err := w.CreateFormFile("documents", "proposal.pdf")
	require.NoError(t, err)
	_, err = part.Write([]byte(document))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	req, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1/owner/events", &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	var e envelope
	require.NoError(t, json.NewDecoder(res.Body).Decode(&e))
	return res.StatusCode, e
}
