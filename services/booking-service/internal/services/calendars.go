package services

import (
	"bytes"
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"lockinspace/booking-service/internal/calendar"
	"lockinspace/booking-service/internal/models"
)

const (
	calendarProblem = "Kalender tidak bisa diambil atau bukan file iCal"
	importHorizon   = 180 * 24 * time.Hour
)

// SetCalendar menyambungkan atau (address kosong) melepas kalender luar satu room, lalu langsung menyinkronkannya.
func (s *Bookings) SetCalendar(ctx context.Context, userID, spaceID, roomID, address string) error {
	space, err := s.ownSpace(ctx, userID, spaceID)
	if err != nil {
		return err
	}
	room, err := space.ForRoom(roomID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(address) == "" {
		return s.repo.DeleteCalendar(ctx, room.ID)
	}
	clean, err := calendar.CleanURL(address)
	if err != nil {
		return RuleError{"Alamat kalender tidak valid"}
	}
	c := models.RoomCalendar{RoomID: room.ID, SpaceID: space.ID, URL: clean, Timezone: space.Timezone}
	// Diunduh dulu: alamat yang salah tidak disimpan.
	busy, err := readCalendar(ctx, c)
	if err != nil {
		return RuleError{calendarProblem}
	}
	if err := s.repo.SaveCalendar(ctx, c); err != nil {
		return err
	}
	return s.repo.ReplaceImported(ctx, c, busy, false)
}

func (s *Bookings) Calendars(ctx context.Context, userID, spaceID string) ([]models.RoomCalendar, error) {
	if _, err := s.ownSpace(ctx, userID, spaceID); err != nil {
		return nil, err
	}
	list, err := s.repo.Calendars(ctx, spaceID)
	for i := range list {
		if u, err := url.Parse(list[i].URL); err == nil {
			list[i].Host = u.Hostname()
		}
	}
	return list, err
}

func readCalendar(ctx context.Context, c models.RoomCalendar) ([]calendar.Busy, error) {
	body, err := calendar.Fetch(ctx, c.URL)
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return calendar.Parse(bytes.NewReader(body), loc, now, now.Add(importHorizon))
}

func (s *Bookings) syncCalendars(ctx context.Context) {
	list, err := s.repo.StaleCalendars(ctx)
	if err != nil {
		slog.Error("kalender luar tidak bisa dibaca", "err", err)
		return
	}
	for _, c := range list {
		busy, err := readCalendar(ctx, c)
		if err := s.repo.ReplaceImported(ctx, c, busy, err != nil); err != nil {
			slog.Error("impor kalender gagal disimpan", "room_id", c.RoomID, "err", err)
		}
	}
}
