package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"strconv"
	"slices"
	"time"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// simulation adalah bagian booking-service dari docs/seed/simulation.json. Akun dan space dirujuk lewat email dan slug-nya.
type simulation struct {
	Vouchers []struct {
		models.VoucherInput
		CreatedBy   string   `json:"created_by"`
		Days        int      `json:"days"`
		Space       string   `json:"space"` // hanya untuk voucher space owner
		ActivatedBy []string `json:"activated_by"`
	} `json:"vouchers"`
	Bookings []simBooking `json:"bookings"`
	Events   []simEvent   `json:"events"`
	Experiences []simExperience `json:"experiences"`
	Author   string       `json:"content_author"` // penyelenggara event contoh
	Payout   struct {
		Owner  string `json:"owner"`
		Amount int64  `json:"amount"`
	} `json:"payout"`
	Users []struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"users"`
}

// simBooking: Day dihitung dari hari ini di kota space-nya; negatif berarti sudah lewat.
type simBooking struct {
	Ref      string `json:"ref"`
	Customer string `json:"customer"`
	Owner    string `json:"owner"`
	Space    string `json:"space"`
	Room     string `json:"room"`
	Day      int    `json:"day"`
	Hour     int    `json:"hour"`
	Hours    int    `json:"hours"`
	Status   string `json:"status"`
	Voucher  string `json:"voucher"`
}

func (b simBooking) times(now time.Time, loc *time.Location) (start, end time.Time) {
	y, m, d := now.In(loc).Date()
	start = time.Date(y, m, d+b.Day, b.Hour, 0, 0, 0, loc)
	return start, start.Add(time.Duration(b.Hours) * time.Hour)
}

// paidBefore: booking simulasi yang sudah selesai dibayar dua hari sebelum jadwalnya.
const paidBefore = 48 * time.Hour

// SeedSimulation memuat voucher, booking, dan payout simulasi lewat jalur penyimpanan yang sama dengan transaksi sungguhan, jadi harga,
// komisi, nomor invoice, dan saldonya dihitung aplikasi. Tidak ada email atau notifikasi yang dikirim. Aman diulang: booking
// dikenali dari payment_ref_id dan voucher dari kodenya, dan yang sudah ada tidak diubah.
func SeedSimulation(ctx context.Context, cfg config.Config, repo *repository.Bookings, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f simulation
	if err := json.Unmarshal(raw, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	s := &Bookings{cfg: cfg, repo: repo}
	admins := map[string]bool{}
	var emails []string
	for _, u := range f.Users {
		emails = append(emails, u.Email)
		admins[u.Email] = u.Role == "superadmin"
	}
	ids, err := s.userIDs(ctx, emails)
	if err != nil {
		return err
	}
	spaces := map[string]string{} // slug ke ID
	for _, email := range emails {
		list, err := s.spacesByOwner(ctx, ids[email])
		if err != nil {
			return err
		}
		for _, sp := range list {
			spaces[sp.Slug] = sp.ID
		}
	}

	now, vouchers, bookings, payouts := time.Now(), 0, 0, 0
	experiences, err := seedExperiences(ctx, cfg, repo, f.Experiences, ids, spaces, now)
	if err != nil {
		return err
	}
	slog.Info("seed experience selesai", "ditambahkan", experiences)
	for _, v := range f.Vouchers {
		role := models.VoucherByOwner
		if admins[v.CreatedBy] {
			role = models.VoucherByAdmin
		}
		_, err := repo.VoucherByCode(ctx, v.Code)
		if err == nil {
			continue
		}
		if !errors.Is(err, repository.ErrVoucherNotFound) {
			return err
		}
		ends := now.AddDate(0, 0, v.Days)
		v.StartsAt, v.EndsAt = &now, &ends
		if v.Space != "" {
			id, ok := spaces[v.Space]
			if !ok {
				return fmt.Errorf("seed voucher %s: space %q belum ada; jalankan seed space-service lebih dulu", v.Code, v.Space)
			}
			v.SpaceID = &id
		}
		if errs := v.Normalize([]string{cfg.Region.Currency}); len(errs) > 0 {
			return fmt.Errorf("seed voucher %s: %v", v.Code, errs)
		}
		saved, err := repo.SaveVoucher(ctx, role, ids[v.CreatedBy], "", v.VoucherInput)
		if err != nil {
			return fmt.Errorf("seed voucher %s: %w", v.Code, err)
		}
		for _, owner := range v.ActivatedBy {
			if err := repo.ActivateVoucher(ctx, ids[owner], saved.ID, true, []string{cfg.Region.Currency}); err != nil {
				return fmt.Errorf("seed voucher %s: %w", v.Code, err)
			}
		}
		vouchers++
	}
	for _, b := range f.Bookings {
		created, err := s.seedBooking(ctx, repo, b, ids[b.Customer], spaces[b.Space], now)
		if err != nil {
			return fmt.Errorf("seed %s: %w", b.Ref, err)
		}
		if created {
			bookings++
		}
	}
	for _, in := range f.Events {
		found, err := repo.HasEventSlug(ctx, in.Slug)
		if err != nil {
			return err
		}
		if found {
			continue
		}
		e, err := in.build(now)
		if err != nil {
			return fmt.Errorf("seed event %s: %w", in.Slug, err)
		}
		e.OrganizerID, e.OrganizerRole, e.Status, e.Currency, e.CommissionPct = ids[f.Author], models.RoleSuperadmin, models.EventPublished, cfg.Region.Currency, 20
		if _, err := repo.CreateEvent(ctx, e); err != nil {
			return fmt.Errorf("seed event %s: %w", in.Slug, err)
		}
	}
	// Owner yang sudah punya payout dianggap sudah pernah di-seed.
	owner := ids[f.Payout.Owner]
	existing, err := repo.Payouts(ctx, owner, "")
	if err != nil {
		return err
	}
	if len(existing) == 0 {
		if _, err := s.RequestPayout(ctx, owner, models.PayoutInput{Amount: f.Payout.Amount}); err != nil {
			return fmt.Errorf("seed payout: %w", err)
		}
		payouts++
	}
	slog.Info("seed simulasi selesai", "voucher_baru", vouchers, "booking_baru", bookings, "payout_baru", payouts)
	return nil
}

// seedBooking melanjutkan booking yang seed-nya terputus sebelum lunas, dan melewati yang sudah selesai dibuat.
func (s *Bookings) seedBooking(ctx context.Context, repo *repository.Bookings, in simBooking, renterID, spaceID string, now time.Time) (bool, error) {
	b, err := repo.ByPaymentRef(ctx, in.Ref)
	if errors.Is(err, repository.ErrNotFound) {
		b, err = s.seedHold(ctx, repo, in, renterID, spaceID, now)
	}
	if err != nil || b.Status != models.StatusPending {
		return false, err
	}
	if in.Status == models.StatusCompleted {
		return true, repo.SeedCompleted(ctx, b.ID, b.StartTime.Add(-paidBefore))
	}
	_, changed, err := repo.ApplyPayment(ctx, b.ID, in.Ref, b.TotalPrice, b.Currency, models.StatusConfirmed)
	return changed, err
}

func (s *Bookings) seedHold(ctx context.Context, repo *repository.Bookings, in simBooking, renterID, spaceID string, now time.Time) (b models.Booking, err error) {
	if spaceID == "" {
		return b, fmt.Errorf("space %q belum ada; jalankan seed space-service lebih dulu", in.Space)
	}
	space, err := s.fetchSpace(ctx, spaceID)
	if err != nil {
		return b, err
	}
	i := slices.IndexFunc(space.Rooms, func(r models.Room) bool { return r.Name == in.Room })
	if i < 0 {
		return b, fmt.Errorf("room %q tidak ada", in.Room)
	}
	room, err := space.ForRoom(space.Rooms[i].ID)
	if err != nil {
		return b, err
	}
	loc, err := room.Location()
	if err != nil {
		return b, err
	}
	start, end := in.times(now, loc)
	if err := errors.Join(room.CheckDuration(in.Hours), room.CheckOpen(start, end)); err != nil {
		return b, err
	}
	country, ok := config.CountryByCurrency(space.Currency)
	if !ok {
		return b, fmt.Errorf("mata uang %q tidak dikenal", space.Currency)
	}
	b, err = repo.Create(ctx, models.Booking{
		SpaceID: space.ID, RoomID: room.ID, SpaceTitle: room.Title, RenterID: renterID, StartTime: start, EndTime: end,
		DurationHours: in.Hours, Currency: space.Currency, Timezone: space.Timezone, Policy: space.Policy,
	}, models.PriceInput{
		OwnerID: space.OwnerID, SpaceID: space.ID, Currency: space.Currency, Subtotal: models.Subtotal(in.Hours, room.PricePerHour),
		VoucherCode: in.Voucher, Fees: models.Fees{Admin: country.CustomerAdminFee, Tax: models.Fraction(country.TaxRate)},
	}, room.Buffer())
	if err != nil {
		return b, err
	}
	return b, repo.SetPayment(ctx, b.ID, in.Ref, "")
}

// userIDs menanyakan ID akun simulasi ke auth-service. Semua email harus ada, supaya tidak ada data tanpa pemilik.
func (s *Bookings) userIDs(ctx context.Context, emails []string) (ids map[string]string, err error) {
	payload, err := json.Marshal(map[string][]string{"emails": emails})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.AuthServiceURL+"/internal/user-ids", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(s.cfg.JWTSecret))
	if _, err := call(req, &ids); err != nil {
		return nil, err
	}
	for _, email := range emails {
		if ids[email] == "" {
			return nil, fmt.Errorf("akun %s belum ada; jalankan seed auth-service lebih dulu", email)
		}
	}
	return ids, nil
}

// simEvent: Day dihitung dari hari ini, seperti booking simulasi.
type simEvent struct {
	Slug  string `json:"slug"`
	Day   int    `json:"day"`
	Hour  int    `json:"hour"`
	Hours int    `json:"hours"`
	models.EventInput
}

// build menyusun event tayang dengan aturan yang sama seperti formulirnya.
func (in simEvent) build(now time.Time) (models.Event, error) {
	loc, err := time.LoadLocation(in.Timezone)
	if err != nil {
		return models.Event{}, err
	}
	y, m, d := now.In(loc).AddDate(0, 0, in.Day).Date()
	start := time.Date(y, m, d, in.Hour, 0, 0, 0, loc)
	input := in.EventInput
	input.Start, input.End = start.Format("2006-01-02T15:04"), start.Add(time.Duration(in.Hours)*time.Hour).Format("2006-01-02T15:04")
	input.Sessions = slices.Clone(input.Sessions)
	for i, s := range input.Sessions {
		if offset, err := strconv.Atoi(s.Day); err == nil {
			input.Sessions[i].Day = start.AddDate(0, 0, offset).Format(time.DateOnly)
		}
	}
	input.Image = "" // Foto contoh berupa link luar, dipasang sesudah diperiksa.
	e, errs := input.Build(in.Timezone, now)
	if len(errs) > 0 {
		return e, fmt.Errorf("%v", errs)
	}
	e.Slug, e.Image = in.Slug, in.Image
	return e, nil
}

// simExperience: experience contoh yang langsung tayang, dengan jadwal di hari-hari mendatang (dihitung dari hari seed).
type simExperience struct {
	Slug  string `json:"slug"`
	Host  string `json:"host"`
	Space string `json:"space"`
	Start string `json:"start"`
	Mode  string `json:"mode"`
	Days  []int  `json:"days"`
	models.ExperienceInput
}

// seedExperiences melewati yang slug-nya sudah ada, jadi aman diulang.
func seedExperiences(ctx context.Context, cfg config.Config, repo *repository.Bookings, list []simExperience, ids, spaces map[string]string, now time.Time) (int, error) {
	existing, err := repo.Experiences(ctx, "")
	if err != nil {
		return 0, err
	}
	have := map[string]bool{}
	for _, e := range existing {
		have[e.Slug] = true
	}
	added := 0
	for _, in := range list {
		if have[in.Slug] {
			continue
		}
		input := in.ExperienceInput
		images := input.CoverImageURL
		if errs := input.Normalize(); len(errs) > 0 {
			return added, fmt.Errorf("seed experience %s: %v", in.Slug, errs)
		}
		e := models.Experience{
			Slug: in.Slug, Title: input.Title, Summary: input.Summary, Description: input.Description, City: input.City, Category: input.Category,
			DurationMinutes: input.DurationMinutes, MeetingPointText: input.MeetingPointText, IncludedItems: input.IncludedItems,
			ExcludedItems: input.ExcludedItems, CoverImageURL: images, GalleryURLs: input.GalleryURLs, OpenPricePerPerson: input.OpenPricePerPerson,
			PrivatePricePerGroup: input.PrivatePricePerGroup, MaxGroupSize: input.MaxGroupSize, Itinerary: input.Itinerary,
			HostID: ids[in.Host], HostRole: models.RoleSpaceowner, CommissionPct: cfg.ExperienceCommissionPct, Currency: "IDR", Timezone: "Asia/Jakarta",
		}
		if id := spaces[in.Space]; id != "" {
			name, _, _ := strings.Cut(in.MeetingPointText, ",")
			e.MeetingSpaceID, e.MeetingSpaceSlug, e.MeetingSpaceName = id, in.Space, name
		}
		id, err := repo.SaveExperience(ctx, e)
		if err != nil {
			return added, fmt.Errorf("seed experience %s: %w", in.Slug, err)
		}
		if _, _, err := repo.SetExperienceStatus(ctx, id, []string{models.ExperienceDraft}, models.ExperiencePublished, "", ""); err != nil {
			return added, err
		}
		batch := models.SlotBatch{Mode: in.Mode, Start: in.Start}
		for _, d := range in.Days {
			batch.Dates = append(batch.Dates, now.AddDate(0, 0, d).Format(time.DateOnly))
		}
		dates, end, capacity, errs := batch.Build(e, now)
		if len(errs) > 0 {
			return added, fmt.Errorf("seed experience %s: %v", in.Slug, errs)
		}
		if _, err := repo.AddSlots(ctx, id, in.Mode, in.Start, end, capacity, dates); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}
