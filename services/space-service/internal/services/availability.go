package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
)

// Availability menanyakan slot kosong ke booking-service, pemilik data booking dan aturan slot.
type Availability struct {
	baseURL, token string
	client         *http.Client
}

func NewAvailability(baseURL, token string) *Availability {
	return &Availability{baseURL, token, &http.Client{Timeout: 5 * time.Second}}
}

// Filter menyisakan space yang salah satu room-nya cocok dan masih punya slot kosong pada date (YYYY-MM-DD, waktu lokal
// tiap space). hours 0 berarti memakai durasi minimal masing-masing room.
func (a *Availability) Filter(ctx context.Context, spaces []models.Space, date string, hours, minCapacity int) ([]models.Space, error) {
	out := []models.Space{}
	if len(spaces) == 0 {
		return out, nil
	}
	type rules struct {
		ID                string                  `json:"id"`
		MinDurationHours  int                     `json:"min_duration_hours"`
		DurationStepHours int                     `json:"duration_step_hours"`
		BufferMinutes     int                     `json:"buffer_minutes"`
		Timezone          string                  `json:"timezone"`
		OperatingHours    []models.OperatingHours `json:"operating_hours"`
		models.Closure
	}
	list := []rules{}
	for _, s := range spaces {
		for _, r := range s.Rooms {
			if r.Matches(minCapacity, hours) {
				list = append(list, rules{r.ID, r.MinDurationHours, r.DurationStepHours, r.BufferMinutes, s.Timezone, s.OperatingHours, r.Closure})
			}
		}
	}
	payload, err := json.Marshal(map[string]any{"date": date, "duration": hours, "spaces": list})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/internal/available-spaces", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(middleware.InternalHeader, a.token)
	res, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("booking-service membalas %s", res.Status)
	}
	var body struct {
		Data struct {
			RoomIDs []string `json:"room_ids"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, err
	}
	free := map[string]bool{}
	for _, id := range body.Data.RoomIDs {
		free[id] = true
	}
	for _, s := range spaces {
		if slices.ContainsFunc(s.Rooms, func(r models.Room) bool { return free[r.ID] }) {
			out = append(out, s)
		}
	}
	return out, nil
}
