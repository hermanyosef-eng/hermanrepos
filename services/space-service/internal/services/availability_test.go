package services

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
)

func TestFilterKetersediaanPerRoom(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Spaces []struct{ ID string } }
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&in))
		asked = nil
		for _, s := range in.Spaces {
			asked = append(asked, s.ID)
		}
		_, _ = io.WriteString(w, `{"data":{"room_ids":["b"]}}`)
	}))
	defer srv.Close()
	room := func(id string, capacity, minHours int) models.Room {
		return models.Room{ID: id, Capacity: capacity, MinDurationHours: minHours, DurationStepHours: 2}
	}
	spaces := []models.Space{{ID: "s1", Rooms: []models.Room{room("a", 4, 1), room("b", 10, 1)}}, {ID: "s2", Rooms: []models.Room{room("c", 10, 2)}}}

	got, err := NewAvailability(srv.URL, "").Filter(t.Context(), spaces, "2030-01-07", 0, 0)
	require.NoError(t, err)
	require.Len(t, got, 1, "satu room kosong sudah cukup")
	assert.Equal(t, "s1", got[0].ID)
	assert.Equal(t, []string{"a", "b", "c"}, asked)

	_, err = NewAvailability(srv.URL, "").Filter(t.Context(), spaces, "2030-01-07", 3, 5)
	require.NoError(t, err)
	assert.Equal(t, []string{"b"}, asked, "hanya room yang cukup besar dan menerima 3 jam")
}
