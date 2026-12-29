//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Space owner lain yang tahu ID space tidak boleh mengubahnya, dan jawabannya sama dengan ID yang tidak ada.
func TestOwnerLainTidakBisaMengubahSpace(t *testing.T) {
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	base := "/provider/spaces/" + s.ID

	media := []map[string]string{{"media_type": "VIDEO", "url": "/seed/curi.mp4"}}
	for i := range 5 {
		media = append(media, map[string]string{"media_type": "IMAGE", "url": fmt.Sprintf("/seed/curi-%d.jpg", i)})
	}
	hours := []map[string]any{{"day_of_week": 1, "open_time": "10:00", "close_time": "18:00"}}
	for path, body := range map[string]any{
		base + "/pause":           map[string]bool{"is_paused": true},
		base + "/location":        map[string]any{"latitude": -6.2, "longitude": 106.8},
		base + "/media":           map[string]any{"media": media},
		base + "/operating-hours": map[string]any{"operating_hours": hours},
		"/spaces/" + s.ID:         map[string]any{"title": "Diambil"},
	} {
		method := http.MethodPut
		if path == "/spaces/"+s.ID {
			method = http.MethodPatch
		}
		call(t, http.StatusNotFound, method, path, other.Token, body)
	}
	assert.True(t, listed(t, s), "space tidak ikut dijeda")
}

func TestCustomerLainTidakBisaMelanjutkanPembayaran(t *testing.T) {
	s := newSpace(t, register(t, "PROVIDER"), 0)
	buyer, other := register(t, "customer"), register(t, "customer")
	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", buyer.Token, bookingBody(s, 10, 11)))
	call(t, http.StatusNotFound, http.MethodGet, "/bookings/"+b.Booking.ID+"/payment", other.Token, nil)
	call(t, http.StatusOK, http.MethodGet, "/bookings/"+b.Booking.ID+"/payment", buyer.Token, nil)
}
