package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/storage"
)

// Upload adalah satu file bukti dari form.
type Upload struct {
	File io.ReadSeeker
	Size int64
}

var evidenceTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "video/mp4": ".mp4", "video/webm": ".webm"}

// UseEvidence memasang penyimpanan privat untuk bukti komplain.
func (s *Bookings) UseEvidence(files storage.Provider) { s.evidence = files }

// sniff membaca jenis file dari isinya, bukan dari nama atau header kiriman client.
func sniff(f io.ReadSeeker) (string, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return http.DetectContentType(bytes.Clone(head[:n])), nil
}

// FileComplaint menyimpan bukti lalu komplainnya. Wajib minimal satu foto dan satu video.
func (s *Bookings) FileComplaint(ctx context.Context, renterID, bookingID, reason string, amount int64, photos []Upload, videos []Upload) (string, error) {
	reason = strings.TrimSpace(reason)
	if !models.ValidNote(reason, 10) {
		return "", InvalidInput{"Jelaskan masalahnya dalam 10 sampai 1000 karakter"}
	}
	if len(photos) < 1 || len(photos) > models.MaxEvidencePhotos || len(videos) != 1 {
		return "", InvalidInput{"Sertakan 1 sampai 5 foto dan 1 video sebagai bukti"}
	}
	max, err := s.repo.Complainable(ctx, bookingID, renterID)
	if err != nil {
		return "", err
	}
	if amount <= 0 || amount > max {
		return "", InvalidInput{"Nominal harus lebih dari 0 dan tidak melebihi nilai sewa"}
	}
	var names []string
	remove := func() {
		for _, name := range names {
			if err := s.evidence.Delete(context.WithoutCancel(ctx), name); err != nil {
				slog.Warn("bukti komplain yang batal tidak terhapus", "file", name, "err", err)
			}
		}
	}
	for i, u := range append(slices.Clone(photos), videos...) {
		video := i >= len(photos)
		kind, err := sniff(u.File)
		if err != nil {
			remove()
			return "", err
		}
		limit, prefix := int64(models.MaxEvidencePhoto), "image/"
		if video {
			limit, prefix = models.MaxEvidenceVideo, "video/"
		}
		ext := evidenceTypes[kind]
		if ext == "" || !strings.HasPrefix(kind, prefix) || u.Size > limit {
			remove()
			return "", InvalidInput{"Foto harus JPG, PNG, atau WebP maksimal 5 MB; video MP4 atau WebM maksimal 50 MB"}
		}
		name := bookingID + "-" + randomName() + ext
		if err := s.evidence.Put(ctx, name, u.File, u.Size, kind); err != nil {
			remove()
			return "", err
		}
		names = append(names, name)
	}
	id, err := s.repo.CreateComplaint(ctx, models.Complaint{BookingID: bookingID, RenterID: renterID, Reason: reason, Evidence: names,
		ProposedAmount: amount, History: []models.ComplaintEntry{{By: models.ByCustomer, Action: "FILE", Amount: amount, At: time.Now()}}})
	if err != nil {
		remove()
		return "", err
	}
	if c, err := s.repo.Complaint(ctx, id); err == nil {
		s.notifyComplaint(c.OwnerID, "Komplain baru untuk "+c.SpaceTitle, "Customer mengajukan komplain. Jawab dalam 3 hari di menu Komplain; dana sewa ditahan sampai selesai.")
	}
	return id, nil
}

func (s *Bookings) notifyComplaint(userID, subject, body string) {
	if userID != "" {
		s.publish(events.NotificationSend, events.Notification{UserID: userID, Subject: subject, Body: body})
	}
}

func (s *Bookings) Complaints(ctx context.Context, userID string) ([]models.Complaint, error) {
	list, err := s.repo.Complaints(ctx, userID)
	for i := range list {
		list[i].Role = list[i].RoleOf(userID)
	}
	return list, err
}

func (s *Bookings) AllComplaints(ctx context.Context) ([]models.Complaint, error) {
	return s.repo.Complaints(ctx, "")
}

// ReplyComplaint adalah jawaban customer atau spaceowner. Komplain orang lain dijawab ErrNotFound.
func (s *Bookings) ReplyComplaint(ctx context.Context, userID, id string, in models.ComplaintReply) error {
	in.Note = strings.TrimSpace(in.Note)
	if !models.ValidNote(in.Note, 0) {
		return InvalidInput{"Catatan maksimal 1000 karakter"}
	}
	c, err := s.repo.Complaint(ctx, id)
	if err != nil {
		return err
	}
	by := c.RoleOf(userID)
	if by == "" {
		return repository.ErrNotFound
	}
	next, ok := c.Apply(by, in)
	if !ok {
		return repository.ErrState
	}
	entry := models.ComplaintEntry{By: by, Action: in.Action, Note: in.Note, At: time.Now()}
	if in.Action == "COUNTER" || in.Action == "ACCEPT" {
		entry.Amount = next.ProposedAmount
	}
	if err := s.repo.UpdateComplaint(ctx, c, next, entry); err != nil {
		return err
	}
	other := c.OwnerID
	if by == models.ByOwner {
		other = c.RenterID
	}
	s.notifyComplaint(other, "Perkembangan komplain "+c.SpaceTitle, "Ada jawaban baru. Buka menu Komplain untuk melihatnya.")
	return nil
}

// DecideComplaint: admin menyetujui nominal yang disepakati atau memutuskan yang diteruskan. 0 berarti tanpa pengembalian.
func (s *Bookings) DecideComplaint(ctx context.Context, adminID, id string, in models.ComplaintDecision) error {
	in.Note = strings.TrimSpace(in.Note)
	c, err := s.repo.Complaint(ctx, id)
	if err != nil {
		return err
	}
	switch {
	case c.RoleOf(adminID) != "" || c.Status != models.ComplaintAgreed && c.Status != models.ComplaintEscalated:
		return repository.ErrState
	case in.Amount < 0 || in.Amount > c.MaxAmount:
		return InvalidInput{"Nominal harus lebih dari 0 dan tidak melebihi nilai sewa"}
	case !models.ValidNote(in.Note, 0):
		return InvalidInput{"Catatan maksimal 1000 karakter"}
	case in.Note == "" && (c.Status != models.ComplaintAgreed || in.Amount != c.ProposedAmount):
		return InvalidInput{"Tulis alasan keputusan di catatan"}
	}
	status := models.ComplaintResolved
	if in.Amount == 0 {
		status = models.ComplaintRejected
	}
	if err := s.repo.DecideComplaint(ctx, id, adminID, status, in.Amount, in.Note,
		models.ComplaintEntry{By: "admin", Action: status, Amount: in.Amount, Note: in.Note, At: time.Now()}); err != nil {
		return err
	}
	for _, user := range []string{c.RenterID, c.OwnerID} {
		s.notifyComplaint(user, "Komplain "+c.SpaceTitle+" sudah diputuskan", "Buka menu Komplain untuk melihat keputusannya.")
	}
	s.creditComplaintRefunds(ctx)
	return nil
}

// creditComplaintRefunds aman diulang: auth-service menolak booking yang sama dua kali.
func (s *Bookings) creditComplaintRefunds(ctx context.Context) {
	list, err := s.repo.UncreditedComplaints(ctx)
	if err != nil {
		slog.Error("refund komplain tidak bisa dibaca", "err", err)
		return
	}
	for _, r := range list {
		r.RefundID = r.CancellationID // di sini berisi ID komplain
		if _, err := s.pay.Refund(ctx, r); err != nil {
			slog.Error("refund komplain belum masuk, akan dicoba lagi", "booking_id", r.BookingID, "err", err)
			continue
		}
		if first, err := s.repo.MarkComplaintCredited(ctx, r.CancellationID); err == nil && first {
			s.publish(events.RefundCredited, events.Refund{UserID: r.UserID, BookingID: r.BookingID, SpaceTitle: r.SpaceTitle, Amount: r.Amount, Currency: r.Currency, Method: r.Method})
		}
	}
}

// ComplaintFile membuka satu bukti, hanya untuk pihak yang terlibat dan admin.
func (s *Bookings) ComplaintFile(ctx context.Context, userID string, admin bool, id, name string) (storage.File, error) {
	c, err := s.repo.Complaint(ctx, id)
	if err != nil {
		return storage.File{}, err
	}
	if !admin && c.RoleOf(userID) == "" || !slices.Contains(c.Evidence, name) {
		return storage.File{}, repository.ErrNotFound
	}
	return s.evidence.Open(ctx, name)
}
