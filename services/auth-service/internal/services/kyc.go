package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path"
	"regexp"
	"slices"
	"time"

	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/storage"
)

const (
	// MaxKYCBytes adalah ukuran satu foto KYC terbesar.
	MaxKYCBytes = 10 << 20
	// KYCFilePath adalah awalan path foto yang disimpan di database.
	KYCFilePath = "/kyc/files/"

	maxKYCFiles  = 20
	kycOrphanAge = 24 * time.Hour
)

// Nama file diawali ID pemiliknya, jadi kepemilikan bisa diperiksa tanpa tabel tambahan.
var kycNameRe = regexp.MustCompile(`^([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})_[a-z0-9-]{20,}\.(jpg|png|webp)$`)

func (s *Identity) kycUser(ctx context.Context, userID string) (models.User, error) {
	u, err := s.store.ByID(ctx, userID)
	if err == nil && u.Role == models.RoleSuperadmin {
		err = ErrKYCNotRequired
	}
	return u, err
}

// SaveKYCFile menyimpan satu foto di folder privat dan mengembalikan nama filenya.
func (s *Identity) SaveKYCFile(ctx context.Context, userID, fileName string, r io.Reader) (string, error) {
	if _, err := s.kycUser(ctx, userID); err != nil {
		return "", err
	}
	left, err := s.pruneKYCFiles(ctx, userID, kycOrphanAge)
	if err != nil {
		return "", err
	}
	if left >= maxKYCFiles {
		return "", ErrKYCTooManyFiles
	}
	return saveImage(ctx, s.cfg.Files, userID+"_", fileName, r, MaxKYCBytes)
}

// pruneKYCFiles menghapus foto yang tidak dipakai pengajuan mana pun dan lebih tua dari minAge.
// Mengembalikan jumlah foto tak terpakai yang tersisa.
func (s *Identity) pruneKYCFiles(ctx context.Context, userID string, minAge time.Duration) (left int, err error) {
	history, err := s.store.KYCByUser(ctx, userID)
	if err != nil {
		return 0, err
	}
	used := map[string]bool{}
	for _, k := range history {
		for _, p := range append([]string{k.IDDocumentURL, k.SelfieWithIDURL}, k.Photo360URL...) {
			used[path.Base(p)] = true
		}
	}
	files, err := s.cfg.Files.List(ctx, userID+"_")
	if err != nil {
		return 0, err
	}
	for _, f := range files {
		if used[f.Name] {
			continue
		}
		if time.Since(f.Modified) < minAge {
			left++
		} else if err := s.cfg.Files.Delete(ctx, f.Name); err != nil && !errors.Is(err, storage.ErrNotFound) {
			slog.Warn("foto KYC lama tidak terhapus", "err", err)
		}
	}
	return left, nil
}

// SubmitKYC mencatat pengajuan baru. Semua foto harus file milik user itu sendiri.
func (s *Identity) SubmitKYC(ctx context.Context, userID string, in models.KYCInput) (models.KYC, error) {
	u, err := s.kycUser(ctx, userID)
	if err != nil {
		return models.KYC{}, err
	}
	if errs := in.Normalize(); len(errs) > 0 {
		return models.KYC{}, InvalidError(errs)
	}
	if in.Phone == "" {
		in.Phone = savedPhone(u)
	}
	if in.Phone == "" {
		return models.KYC{}, InvalidError{models.PhoneRequired}
	}
	if c := deref(u.RegisteredCountry); c != "" && c != in.Country {
		return models.KYC{}, CountryError(models.DocCountryRule)
	}
	phone, unchanged, err := phoneFor(in.Country, in.Phone, u)
	if err != nil {
		return models.KYC{}, err
	}
	for _, name := range in.Files() {
		m := kycNameRe.FindStringSubmatch(name)
		if m == nil || m[1] != userID {
			return models.KYC{}, ErrKYCFile
		}
		ok, err := s.cfg.Files.Exists(ctx, name)
		if err != nil {
			return models.KYC{}, err
		}
		if !ok {
			return models.KYC{}, ErrKYCFile
		}
	}
	k := models.KYC{UserID: userID, Country: in.Country, DocumentType: in.DocumentType, IDNumber: in.IDNumber,
		FullName: in.FullName, Address: in.Address, Details: in.Details, IDDocumentURL: KYCFilePath + in.IDDocument, SelfieWithIDURL: KYCFilePath + in.SelfieWithID}
	for _, name := range in.Photo360 {
		k.Photo360URL = append(k.Photo360URL, KYCFilePath+name)
	}
	if k, err = s.store.CreateKYC(ctx, k, phone, unchanged); errors.Is(err, repository.ErrCountryChanged) {
		return k, CountryError(models.DocCountryRule)
	} else if err != nil {
		return k, err
	}
	if _, err := s.pruneKYCFiles(ctx, userID, 0); err != nil {
		slog.Warn("foto KYC yang tidak dipakai belum dibersihkan", "err", err)
	}
	event := events.KYCSubmitted
	if s.cfg.AutoVerify {
		if k, err = s.store.ReviewKYC(ctx, k.ID, "", models.KYCDecision{Status: models.KYCVerified}); err != nil {
			return k, err
		}
		event = events.KYCReviewed // Admin tidak diminta memeriksa apa pun; yang diberi tahu pengirimnya.
	}
	s.publish(event, events.KYC{ID: k.ID, UserID: userID, UserName: u.FullName, UserRole: u.Role, Status: k.Status})
	return k.Masked(), nil
}

// MyKYC mengembalikan pengajuan terakhir, atau nil.
func (s *Identity) MyKYC(ctx context.Context, userID string) (*models.KYC, error) {
	list, err := s.store.KYCByUser(ctx, userID)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	k := list[0].Masked()
	return &k, nil
}

// KYCQueue: co_admin tidak melihat pengajuan admin lain, karena hanya superadmin yang boleh memutuskannya.
func (s *Identity) KYCQueue(ctx context.Context, role, status string) ([]models.KYCReview, error) {
	list, err := s.store.KYCQueue(ctx, status)
	if role != models.RoleSuperadmin {
		list = slices.DeleteFunc(list, func(k models.KYCReview) bool { return models.IsAdmin(k.UserRole) })
	}
	return list, err
}

// ReviewKYC memutuskan pengajuan. Admin tidak bisa menilai dirinya sendiri, dan co_admin tidak bisa menilai admin lain.
func (s *Identity) ReviewKYC(ctx context.Context, adminID, id string, d models.KYCDecision) (models.KYC, error) {
	if errs := d.Normalize(); len(errs) > 0 {
		return models.KYC{}, InvalidError(errs)
	}
	k, err := s.store.KYC(ctx, id)
	if err != nil {
		return k, err
	}
	admin, err := s.store.ByID(ctx, adminID)
	if err != nil {
		return k, err
	}
	target, err := s.store.ByID(ctx, k.UserID)
	if err != nil {
		return k, err
	}
	if admin.ID == target.ID || !admin.CanManage(target) {
		return models.KYC{}, ErrNotAllowed
	}
	if k, err = s.store.ReviewKYC(ctx, id, adminID, d); err != nil {
		return k, err
	}
	s.publish(events.KYCReviewed, events.KYC{ID: k.ID, UserID: k.UserID, UserName: target.FullName, UserRole: target.Role, Status: d.Status, Reason: d.Reason})
	return k, nil
}

// KYCFile membuka foto untuk pemiliknya, atau admin yang berhak memutuskan pengajuannya.
// Untuk orang lain foto itu dianggap tidak ada.
func (s *Identity) KYCFile(ctx context.Context, userID, name string) (storage.File, error) {
	m := kycNameRe.FindStringSubmatch(name)
	if m == nil {
		return storage.File{}, ErrKYCFile
	}
	if m[1] != userID {
		viewer, err := s.store.ByID(ctx, userID)
		if err != nil {
			return storage.File{}, err
		}
		if viewer.AdminGate(time.Now()) != "" {
			return storage.File{}, ErrKYCFile
		}
		owner, err := s.store.ByID(ctx, m[1])
		if err != nil || !viewer.CanManage(owner) {
			return storage.File{}, ErrKYCFile
		}
	}
	file, err := s.cfg.Files.Open(ctx, name)
	if errors.Is(err, storage.ErrNotFound) {
		err = ErrKYCFile
	}
	return file, err
}

// ValidKYCStatus: kosong berarti tidak difilter.
func ValidKYCStatus(s string) bool {
	return slices.Contains([]string{"", models.KYCPending, models.KYCVerified, models.KYCRejected}, s)
}
