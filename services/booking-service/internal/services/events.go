package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/storage"
)

// ErrEventOverlap: ruangan yang dipilih sudah terisi di jam acara.
var ErrEventOverlap = errors.New("jam itu sudah terisi di ruangan yang dipilih")

// CreateEvent: event admin langsung tayang, milik space owner menunggu persetujuan. Ruangan hanya bisa dipilih pemiliknya.
func (s *Bookings) CreateEvent(ctx context.Context, userID, role string, in models.EventInput, docs []EventFile) (models.Event, []string, error) {
	var none models.Event
	admin := slices.Contains(models.Admins, role)
	var space models.SpaceRules
	timezone := in.Timezone
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	var roomID string
	if in.SpaceID != "" && !admin {
		var err error
		if space, err = s.ownSpace(ctx, userID, in.SpaceID); err != nil {
			return none, nil, err
		}
		room, err := space.ForRoom(in.RoomID)
		if err != nil {
			return none, nil, err
		}
		roomID, timezone = room.ID, space.Timezone
		if strings.TrimSpace(in.Venue) == "" {
			in.Venue = space.Title
		}
	}
	e, errs := in.Build(timezone, time.Now())
	if image := strings.TrimSpace(in.Image); image != "" {
		name, ours := strings.CutPrefix(image, s.cfg.PublicAPIURL+"/media/")
		if s.cfg.PublicAPIURL == "" || !ours || name == "" || strings.ContainsAny(name, "/\\?#") {
			errs = append(errs, "Foto event harus hasil upload")
		}
		e.Image = image
	}
	// Space owner wajib melampirkan dokumen; admin boleh.
	kinds, err := checkDocuments(docs, !admin)
	if err != nil {
		return none, nil, err
	}
	if kinds == nil {
		errs = append(errs, "Lampirkan 1 sampai 10 dokumen pendukung PDF, JPG, atau PNG, maksimal 5 MB per file")
	}
	if len(errs) > 0 {
		return none, errs, nil
	}
	if e.CommissionPct, err = s.repo.TicketCommission(ctx); err != nil {
		return none, nil, err
	}
	e.Latitude, e.Longitude = in.Latitude, in.Longitude
	if !models.ValidPoint(in.Latitude, in.Longitude) {
		return none, []string{"Koordinat titik kumpul tidak valid"}, nil
	}
	if id := strings.TrimSpace(in.CommunityID); id != "" {
		c, err := s.community(ctx, id, userID)
		if err != nil || !c.Approved || !c.Leader {
			return none, []string{"Pilih komunitas tayang yang kamu pimpin"}, nil
		}
		e.CommunityID = id
	}
	e.OrganizerID, e.OrganizerRole, e.Slug, e.Currency = userID, role, models.EventSlug(e.Title, randomName()[:8]), "IDR"
	if roomID != "" {
		e.SpaceID, e.RoomID, e.SpaceName, e.SpaceSlug, e.Currency = space.ID, roomID, space.Title, space.Slug, space.Currency
		// Bentrok diberi tahu sekarang, bukan baru saat admin menyetujui.
		busy, err := s.repo.Busy(ctx, []string{roomID}, e.StartTime, e.EndTime, "")
		if err != nil {
			return none, nil, err
		}
		if len(busy[roomID]) > 0 {
			return none, nil, ErrEventOverlap
		}
	}
	e.Status = models.EventPending
	if admin {
		e.Status = models.EventPublished
	}
	if e.Documents, err = s.storeDocuments(ctx, docs, kinds); err != nil {
		return none, nil, err
	}
	out, err := s.repo.CreateEvent(ctx, e)
	return out, nil, err
}

func (s *Bookings) PublicEvents(ctx context.Context, date string, page, perPage int) ([]models.Event, int, error) {
	list, total, err := s.repo.PublicEvents(ctx, date, perPage, (page-1)*perPage)
	return list, (total + perPage - 1) / perPage, err
}

func (s *Bookings) PublicEvent(ctx context.Context, slug string) (models.Event, error) {
	return s.repo.PublicEvent(ctx, slug)
}

func (s *Bookings) Events(ctx context.Context, organizerID string) ([]models.Event, error) {
	return s.repo.Events(ctx, organizerID)
}

func (s *Bookings) ReviewEvent(ctx context.Context, id, adminID, note string) error {
	if note == "" { // menyetujui; menolak tidak perlu identitas
		organizerID, role, err := s.repo.EventOrganizer(ctx, id)
		if err != nil {
			return err
		}
		if role == models.RoleSpaceowner {
			if err := s.requireVerifiedHost(ctx, organizerID); err != nil {
				return err
			}
		}
	}
	if note == "" {
		organizerID, _, err := s.repo.EventOrganizer(ctx, id)
		if err != nil {
			return err
		}
		community, err := s.repo.EventCommunity(ctx, id)
		if err != nil {
			return err
		}
		if community != "" {
			leads, err := s.stillLeads(ctx, community, organizerID)
			if err != nil {
				return err
			}
			if !leads {
				if err := s.repo.DetachEventCommunity(ctx, id); err != nil {
					return err
				}
			}
		}
	}
	e, err := s.repo.ReviewEvent(ctx, id, adminID, note)
	if err != nil {
		s.removeDocuments(ctx, e.Documents)
		return err
	}
	if e.Status == models.EventRejected {
		s.notify(e.OrganizerID, "Event kamu ditolak", fmt.Sprintf("Event %q belum bisa tayang.\n\nAlasan: %s", e.Title, note))
		return nil
	}
	s.notify(e.OrganizerID, "Event kamu sudah tayang", fmt.Sprintf("Event %q disetujui. Jadwalnya tidak bisa dibatalkan atau dipindah.\n\n%s/events/%s", e.Title, s.cfg.PublicAppURL, e.Slug))
	return nil
}

func (s *Bookings) PinEvent(ctx context.Context, id string, pinned bool) error {
	return s.repo.PinEvent(ctx, id, pinned)
}

func (s *Bookings) DeleteEvent(ctx context.Context, id, organizerID string) error {
	files, err := s.repo.EventDocumentFiles(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteEvent(ctx, id, organizerID); err != nil {
		return err
	}
	docs := make([]models.EventDocument, len(files))
	for i, f := range files {
		docs[i].File = f
	}
	s.removeDocuments(ctx, docs)
	return nil
}

// EventFile adalah satu lampiran pengajuan event.
type EventFile struct {
	Upload
	Name string
}

var documentTypes = map[string]string{"application/pdf": ".pdf", "image/jpeg": ".jpg", "image/png": ".png"}

// checkDocuments membaca jenis tiap file dari isinya. Hasil nil berarti jumlah, jenis, atau ukurannya tidak diterima.
func checkDocuments(docs []EventFile, required bool) ([]string, error) {
	if len(docs) > models.MaxEventDocuments || (required && len(docs) == 0) {
		return nil, nil
	}
	kinds := make([]string, len(docs))
	for i, d := range docs {
		kind, err := sniff(d.File)
		if err != nil {
			return nil, err
		}
		if documentTypes[kind] == "" || d.Size > models.MaxEventDocument {
			return nil, nil
		}
		kinds[i] = kind
	}
	return kinds, nil
}

func (s *Bookings) storeDocuments(ctx context.Context, docs []EventFile, kinds []string) (out []models.EventDocument, err error) {
	for i, d := range docs {
		file := "event-" + randomName() + documentTypes[kinds[i]]
		if err := s.evidence.Put(ctx, file, d.File, d.Size, kinds[i]); err != nil {
			s.removeDocuments(ctx, out)
			return nil, err
		}
		name := []rune(strings.TrimSpace(d.Name))
		out = append(out, models.EventDocument{File: file, Name: string(name[:min(len(name), 150)])})
	}
	return out, nil
}

func (s *Bookings) removeDocuments(ctx context.Context, docs []models.EventDocument) {
	for _, d := range docs {
		if err := s.evidence.Delete(context.WithoutCancel(ctx), d.File); err != nil {
			slog.Warn("dokumen event tidak terhapus", "file", d.File, "err", err)
		}
	}
}

// EventDocumentFile membuka dokumen untuk penyelenggaranya atau admin.
func (s *Bookings) EventDocumentFile(ctx context.Context, userID string, admin bool, eventID, file string) (storage.File, string, error) {
	name, err := s.repo.EventDocument(ctx, eventID, file, userID, admin)
	if err != nil {
		return storage.File{}, "", err
	}
	f, err := s.evidence.Open(ctx, file)
	return f, name, err
}

func (s *Bookings) TicketCommission(ctx context.Context) (int, error) { return s.repo.TicketCommission(ctx) }

// SetTicketCommission berlaku untuk event yang dibuat sesudahnya.
func (s *Bookings) SetTicketCommission(ctx context.Context, pct int, adminID string) error {
	if pct < 0 || pct > 100 {
		return RuleError{"Bagi hasil harus 0 sampai 100 persen"}
	}
	return s.repo.SetTicketCommission(ctx, pct, adminID)
}
