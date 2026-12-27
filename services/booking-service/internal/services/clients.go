package services

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

var (
	ErrSpaceNotFound = errors.New("space tidak ditemukan")
	ErrSpaceInactive = errors.New("space sedang tidak aktif")
	httpClient       = &http.Client{Timeout: 5 * time.Second}
)

// call mengirim request dan membuka envelope {"data": ...} ke out.
func call(req *http.Request, out any) (int, error) {
	res, err := httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return res.StatusCode, fmt.Errorf("%s membalas %s", req.URL.Host, res.Status)
	}
	return res.StatusCode, json.NewDecoder(res.Body).Decode(&struct {
		Data any `json:"data"`
	}{out})
}

// fetchSpace memuat space yang bisa dibooking.
func (s *Bookings) fetchSpace(ctx context.Context, id string) (models.SpaceRules, error) {
	return s.fetchSpaceFor(ctx, id, false)
}

// fetchSpaceFor: booked berarti customer sudah punya booking di sana, jadi space yang dijeda pemiliknya tetap boleh dipakai.
func (s *Bookings) fetchSpaceFor(ctx context.Context, id string, booked bool) (models.SpaceRules, error) {
	var rules models.SpaceRules
	status, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/spaces/"+id, &rules)
	if status == http.StatusNotFound {
		return rules, ErrSpaceNotFound
	}
	if err == nil && !rules.IsAvailable && !(booked && rules.IsServing) {
		return rules, ErrSpaceInactive
	}
	if rules.Timezone == "" {
		rules.Timezone = s.cfg.Region.Timezone
	}
	return rules, err
}

type roomCalendar struct {
	Title    string `json:"title"`
	Location string `json:"location"`
}

// roomCalendar menanyakan ke space-service apakah token feed kalender ini milik room-nya. Token dikirim di body, supaya tidak tercatat di log.
func (s *Bookings) roomCalendar(ctx context.Context, roomID, token string) (out roomCalendar, err error) {
	body, err := json.Marshal(map[string]string{"token": token})
	if err != nil {
		return out, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.SpaceServiceURL+"/internal/rooms/"+roomID+"/calendar", bytes.NewReader(body))
	if err != nil {
		return out, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(s.cfg.JWTSecret))
	status, err := call(req, &out)
	if status == http.StatusNotFound {
		err = repository.ErrNotFound
	}
	return out, err
}

func (s *Bookings) get(ctx context.Context, url string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(s.cfg.JWTSecret))
	return call(req, out)
}

func (s *Bookings) spacesByOwner(ctx context.Context, ownerID string) ([]models.SpaceSummary, error) {
	var list []models.SpaceSummary
	_, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/space-summaries?owner_id="+ownerID, &list)
	return list, err
}

func (s *Bookings) spacesByID(ctx context.Context, ids []string) (map[string]models.SpaceSummary, error) {
	out := map[string]models.SpaceSummary{}
	if len(ids) == 0 {
		return out, nil
	}
	var list []models.SpaceSummary
	_, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/space-summaries?ids="+joinIDs(ids), &list)
	for _, sp := range list {
		out[sp.ID] = sp
	}
	return out, err
}

// users mengambil nama dan status akun dari auth-service. ID kosong dilewati.
func (s *Bookings) users(ctx context.Context, ids ...string) (map[string]models.UserInfo, error) {
	out := map[string]models.UserInfo{}
	joined := joinIDs(ids)
	if joined == "" {
		return out, nil
	}
	var list []models.UserInfo
	_, err := s.get(ctx, s.cfg.AuthServiceURL+"/internal/users?ids="+joined, &list)
	for _, u := range list {
		out[u.ID] = u
	}
	return out, err
}

// ContactOpen: customer dan host boleh bertukar kontak selama ada booking lunas yang masih berjalan. Syaratnya sama dengan ShowsContact.
func (s *Bookings) ContactOpen(ctx context.Context, renterID, ownerID string) (bool, error) {
	return s.repo.HasPaidBooking(ctx, renterID, ownerID)
}

// hostContacts memetakan ID booking ke kontak host-nya, hanya untuk booking yang boleh melihatnya. Kalau auth-service tidak menjawab,
// nomor lokasinya tetap ada.
func (s *Bookings) hostContacts(ctx context.Context, list []models.Booking, spaces map[string]models.SpaceSummary) map[string]*models.HostContact {
	owner := func(b models.Booking) string { return cmp.Or(b.OwnerID, spaces[b.SpaceID].OwnerID) }
	var owners []string
	for _, b := range list {
		if b.ShowsContact() {
			owners = append(owners, owner(b))
		}
	}
	users, err := s.users(ctx, owners...)
	if err != nil {
		slog.Warn("kontak host tidak bisa dimuat", "err", err)
	}
	out := map[string]*models.HostContact{}
	for _, b := range list {
		brand := users[owner(b)]
		c := models.HostContact{Phone: cmp.Or(spaces[b.SpaceID].ContactPhone, brand.ContactPhone), Email: brand.ContactEmail}
		if b.ShowsContact() && c != (models.HostContact{}) {
			out[b.ID] = &c
		}
	}
	return out
}

// reviewedBookings berisi booking milik renterID yang sudah diulas. Hanya ditanyakan kalau ada booking yang sudah selesai.
func (s *Bookings) reviewedBookings(ctx context.Context, renterID string, list []models.Booking) (map[string]bool, error) {
	if !slices.ContainsFunc(list, func(b models.Booking) bool { return b.Status == models.StatusCompleted }) {
		return nil, nil
	}
	var ids []string
	if _, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/users/"+renterID+"/reviewed-bookings", &ids); err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func joinIDs(ids []string) string {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == "" })
	slices.Sort(ids)
	return strings.Join(slices.Compact(ids), ",")
}
