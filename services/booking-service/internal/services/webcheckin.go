package services

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// SelfCheckinOpens: customer bisa check-in sendiri mulai satu jam sebelum jadwalnya, sampai sesinya selesai.
const SelfCheckinOpens = time.Hour

var (
	// ErrCheckinCode: kode di URL check-in tidak dikenal.
	ErrCheckinCode = errors.New("kode check-in tidak dikenal")
	// ErrNoBookingNow: customer tidak punya booking yang bisa check-in sekarang di space ini.
	ErrNoBookingNow = errors.New("tidak ada booking untuk check-in sekarang")
	ErrPortalOff    = errors.New("portal staf tidak aktif")
	ErrPINWrong     = errors.New("PIN staf salah")
	ErrPINLocked    = errors.New("PIN staf terlalu sering dicoba")
	// ErrStaffSession: token staf tidak sah, berakhir, milik space lain, atau PIN-nya sudah diganti.
	ErrStaffSession = errors.New("sesi staf tidak berlaku")
)

type checkinSpace struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Timezone        string            `json:"timezone"`
	StaffPINVersion int64             `json:"staff_pin_version"`
	Rooms           map[string]string `json:"rooms"`
}

// QR customer dan portal staf memakai kode yang berbeda.
const (
	customerCheckin = "/internal/checkin/"
	staffCheckin    = "/internal/staff-checkin/"
)

// checkinSpace: code sudah diperiksa handler, jadi aman ditaruh di URL.
func (s *Bookings) checkinSpace(ctx context.Context, path, code string) (out checkinSpace, err error) {
	status, err := s.get(ctx, s.cfg.SpaceServiceURL+path+code, &out)
	if status == http.StatusNotFound {
		err = ErrCheckinCode
	}
	out.Timezone = cmp.Or(out.Timezone, s.cfg.Region.Timezone)
	return out, err
}

// SelfCheckin adalah isi halaman yang dibuka customer dari QR di lokasi. Booking nil berarti belum ada yang bisa check-in sekarang;
// NextStart adalah jadwal berikutnya di space ini kalau ada.
type SelfCheckin struct {
	SpaceTitle string     `json:"space_title"`
	Timezone   string     `json:"timezone"`
	Booking    *Ticket    `json:"booking"`
	NextStart  *time.Time `json:"next_start_time"`
	OpensAt    *time.Time `json:"opens_at"`
}

// pickCheckin memilih booking yang waktunya check-in. Yang belum check-in didahulukan, lalu yang jadwalnya paling awal.
func pickCheckin(list []models.Booking, spaceID string, now time.Time) (current, next *models.Booking) {
	better := func(b, old *models.Booking) bool {
		if old == nil || b.Status != old.Status {
			return old == nil || b.Status == models.StatusConfirmed
		}
		return b.StartTime.Before(old.StartTime)
	}
	for i := range list {
		b := &list[i]
		if b.SpaceID != spaceID || !b.EndTime.After(now) || b.Status != models.StatusConfirmed && b.Status != models.StatusCheckedIn {
			continue
		}
		if b.StartTime.Add(-SelfCheckinOpens).After(now) {
			if next == nil || b.StartTime.Before(next.StartTime) {
				next = b
			}
		} else if better(b, current) {
			current = b
		}
	}
	return current, next
}

func (s *Bookings) selfCheckin(ctx context.Context, renterID, code string) (space checkinSpace, current, next *models.Booking, err error) {
	if space, err = s.checkinSpace(ctx, customerCheckin, code); err != nil {
		return space, nil, nil, err
	}
	list, err := s.repo.ByRenter(ctx, renterID)
	current, next = pickCheckin(list, space.ID, time.Now())
	return space, current, next, err
}

func (s *Bookings) FindSelfCheckin(ctx context.Context, renterID, code string) (SelfCheckin, error) {
	space, current, next, err := s.selfCheckin(ctx, renterID, code)
	out := SelfCheckin{SpaceTitle: space.Title, Timezone: space.Timezone}
	if current != nil {
		t := ticket(*current)
		out.Booking = &t
	} else if next != nil {
		opens := next.StartTime.Add(-SelfCheckinOpens)
		out.NextStart, out.OpensAt = &next.StartTime, &opens
	}
	return out, err
}

type SelfCheckinResult struct {
	Ticket
	AlreadyCheckedIn bool `json:"already_checked_in"`
}

func (s *Bookings) DoSelfCheckin(ctx context.Context, renterID, code string) (SelfCheckinResult, error) {
	_, current, _, err := s.selfCheckin(ctx, renterID, code)
	if err != nil {
		return SelfCheckinResult{}, err
	}
	if current == nil {
		return SelfCheckinResult{}, ErrNoBookingNow
	}
	b, first, err := s.arrive(ctx, current.ID, renterID)
	return SelfCheckinResult{ticket(b), !first}, err
}

type StaffSession struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// StaffLogin menukar PIN dengan sesi yang hanya berlaku untuk satu space. PIN diperiksa space-service dan dikirim di body, supaya tidak
// tercatat di log.
func (s *Bookings) StaffLogin(ctx context.Context, code, pin string) (StaffSession, error) {
	body, err := json.Marshal(map[string]string{"pin": pin})
	if err != nil {
		return StaffSession{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.SpaceServiceURL+staffCheckin+code+"/verify-pin", bytes.NewReader(body))
	if err != nil {
		return StaffSession{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(s.cfg.JWTSecret))
	var space checkinSpace
	status, err := call(req, &space)
	switch status {
	case http.StatusNotFound:
		err = ErrCheckinCode
	case http.StatusForbidden:
		err = ErrPortalOff
	case http.StatusUnauthorized:
		err = ErrPINWrong
	case http.StatusTooManyRequests:
		err = ErrPINLocked
	}
	if err != nil {
		return StaffSession{}, err
	}
	token, expires, err := middleware.StaffToken(s.cfg.JWTSecret, space.ID, space.StaffPINVersion, time.Now())
	return StaffSession{token, expires}, err
}

// staffSpace memastikan sesi staf masih berlaku untuk space di URL. PIN yang diganti atau dimatikan langsung memutus sesinya.
func (s *Bookings) staffSpace(ctx context.Context, code, authorization string) (checkinSpace, error) {
	cl, ok := middleware.ParseStaff(s.cfg.JWTSecret, authorization)
	if !ok {
		return checkinSpace{}, ErrStaffSession
	}
	space, err := s.checkinSpace(ctx, staffCheckin, code)
	if err == nil && (space.ID != cl.SpaceID || space.StaffPINVersion != cl.PINVersion) {
		err = ErrStaffSession
	}
	return space, err
}

// StaffBooking adalah satu baris di portal staf. Sengaja tanpa nominal uang, kontak, nama asli, dan ID penyewa.
type StaffBooking struct {
	ID           string     `json:"id"`
	BookingCode  string     `json:"booking_code"`
	RoomName     string     `json:"room_name"`
	CustomerName string     `json:"customer_display_name"`
	StartAt      time.Time  `json:"start_at"`
	EndAt        time.Time  `json:"end_at"`
	Status       string     `json:"status"`
	CheckedInAt  *time.Time `json:"checked_in_at"`
}

type StaffDay struct {
	SpaceTitle string         `json:"space_title"`
	Timezone   string         `json:"timezone"`
	Bookings   []StaffBooking `json:"bookings"`
}

func (s *Bookings) staffRow(b models.Booking, space checkinSpace, users map[string]models.UserInfo) StaffBooking {
	code := strings.ToUpper(b.ID[:min(8, len(b.ID))])
	if b.InvoiceNumber != nil {
		code = *b.InvoiceNumber
	}
	return StaffBooking{b.ID, code, cmp.Or(space.Rooms[b.RoomID], b.SpaceTitle), users[b.RenterID].PublicName, b.StartTime, b.EndTime, b.Status, b.CheckedInAt}
}

// today memuat booking lunas yang berlangsung hari ini menurut zona waktu space, termasuk yang melewati tengah malam.
func (s *Bookings) today(ctx context.Context, space checkinSpace) ([]models.Booking, error) {
	loc, err := time.LoadLocation(space.Timezone)
	if err != nil {
		return nil, err
	}
	now := time.Now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return s.repo.PaidBetween(ctx, space.ID, from, from.AddDate(0, 0, 1))
}

func (s *Bookings) publicUsers(ctx context.Context, list ...models.Booking) map[string]models.UserInfo {
	ids := make([]string, len(list))
	for i, b := range list {
		ids[i] = b.RenterID
	}
	users, err := s.users(ctx, ids...)
	if err != nil { // Daftarnya tetap berguna tanpa nama.
		slog.Warn("nama penyewa tidak bisa dimuat", "err", err)
	}
	return users
}

func (s *Bookings) StaffBookings(ctx context.Context, code, authorization string) (StaffDay, error) {
	space, err := s.staffSpace(ctx, code, authorization)
	if err != nil {
		return StaffDay{}, err
	}
	list, err := s.today(ctx, space)
	if err != nil {
		return StaffDay{}, err
	}
	users := s.publicUsers(ctx, list...)
	out := StaffDay{space.Title, space.Timezone, make([]StaffBooking, len(list))}
	for i, b := range list {
		out.Bookings[i] = s.staffRow(b, space, users)
	}
	return out, nil
}

// StaffCheckin hanya untuk booking yang ada di daftar hari ini. Booking lain dijawab sama dengan booking yang tidak ada.
func (s *Bookings) StaffCheckin(ctx context.Context, code, authorization, bookingID string) (StaffBooking, error) {
	space, err := s.staffSpace(ctx, code, authorization)
	if err != nil {
		return StaffBooking{}, err
	}
	list, err := s.today(ctx, space)
	if err != nil {
		return StaffBooking{}, err
	}
	for _, b := range list {
		if !strings.EqualFold(b.ID, bookingID) {
			continue
		}
		b, first, err := s.arrive(ctx, b.ID, "")
		if err != nil {
			return StaffBooking{}, err
		}
		if first {
			slog.Info("check-in lewat portal staf", "booking_id", b.ID, "space_id", space.ID)
		}
		return s.staffRow(b, space, s.publicUsers(ctx, b)), nil
	}
	return StaffBooking{}, repository.ErrNotFound
}
