package services

import (
	"unicode/utf8"
	"strings"
	"cmp"
	"context"
	"errors"
	"fmt"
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
	MaxKYCBytes = 5 << 20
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
		for _, p := range kycPaths(k) {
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
	if k, err = s.protect(k); err != nil {
		return models.KYC{}, err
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
		if k, err = s.store.ReviewKYC(ctx, k.ID, "", models.KYCDecision{Status: models.KYCVerified, PurgeFiles: s.cfg.PurgeVerified}); err != nil {
			return k, err
		}
		k = s.purgeNow(ctx, k, "", "", s.cfg.PurgeVerified)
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
	if err != nil {
		return nil, err
	}
	for i := range list {
		if sealed := list[i].IDNumberEncrypted; sealed != "" && list[i].Status == models.KYCPending && list[i].UserActive {
			if list[i].IDNumber, err = s.cfg.Keys.Open(sealed); err != nil {
				return nil, fmt.Errorf("nomor identitas tidak bisa dibuka: %w", err)
			}
		}
	}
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
	d.PurgeFiles = d.Status == models.KYCVerified && s.cfg.PurgeVerified
	if k, err = s.store.ReviewKYC(ctx, id, adminID, d); err != nil {
		return k, err
	}
	k = s.purgeNow(ctx, k, adminID, d.IP, d.PurgeFiles)
	s.publish(events.KYCReviewed, events.KYC{ID: k.ID, UserID: k.UserID, UserName: target.FullName, UserRole: target.Role, Status: d.Status, Reason: d.Reason})
	return k, nil
}

// KYCFile membuka foto untuk pemiliknya, atau admin yang berhak memutuskan pengajuannya.
// Untuk orang lain foto itu dianggap tidak ada.
func (s *Identity) KYCFile(ctx context.Context, userID, name, ip string) (storage.File, error) {
	m := kycNameRe.FindStringSubmatch(name)
	if m == nil {
		return storage.File{}, ErrKYCFile
	}
	// Foto pengajuan yang sudah diputuskan menjadi arsip: pemiliknya pun tidak bisa membukanya lewat sini.
	history, err := s.store.KYCByUser(ctx, m[1])
	if err != nil {
		return storage.File{}, err
	}
	i := slices.IndexFunc(history, func(k models.KYC) bool { return slices.Contains(kycPaths(k), KYCFilePath+name) })
	if m[1] != userID {
		viewer, err := s.store.ByID(ctx, userID)
		if err != nil {
			return storage.File{}, err
		}
		if viewer.AdminGate(time.Now()) != "" {
			return storage.File{}, ErrKYCFile
		}
		owner, err := s.store.ByID(ctx, m[1])
		// Admin hanya membuka foto yang memang diajukan.
		if err != nil || !viewer.CanManage(owner) || i < 0 {
			return storage.File{}, ErrKYCFile
		}
	}
	if i >= 0 {
		// Akun yang nonaktif terkunci juga, walaupun pengajuannya belum diperiksa.
		owner, err := s.store.ByID(ctx, m[1])
		if err != nil {
			return storage.File{}, err
		}
		if history[i].Status != models.KYCPending || !owner.IsActive {
			return storage.File{}, ErrKYCArchived
		}
	}
	if m[1] != userID {
		// Setiap pembukaan tercatat sebelum isinya dikirim.
		if err := s.store.LogKTPAccess(ctx, history[i].ID, userID, models.KTPView, ip); err != nil {
			return storage.File{}, err
		}
	}
	file, err := s.cfg.Files.Open(ctx, name)
	if errors.Is(err, storage.ErrNotFound) {
		err = ErrKYCFile
	}
	return file, err
}

func kycPaths(k models.KYC) []string {
	return append([]string{k.IDDocumentURL, k.SelfieWithIDURL}, k.Photo360URL...)
}

// protect mengganti nomor polos dengan empat digit terakhir, hash, dan salinan terenkripsi.
func (s *Identity) protect(k models.KYC) (models.KYC, error) {
	sealed, err := s.cfg.Keys.Seal(k.IDNumber)
	if err != nil {
		return k, err
	}
	k.IDNumberHash, k.IDNumberEncrypted = s.cfg.Keys.Hash(k.Country, k.DocumentType, k.IDNumber), sealed
	return k.Masked(), nil
}

// ProtectExisting melindungi nomor pada pengajuan yang dibuat sebelum enkripsi dipasang. Aman diulang.
func (s *Identity) ProtectExisting(ctx context.Context) error {
	list, err := s.store.UnprotectedKYC(ctx)
	if err != nil {
		return err
	}
	for _, k := range list {
		if k, err = s.protect(k); err != nil {
			return err
		}
		if err := s.store.ProtectKYC(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

// AdminKYCFile membuka satu foto pengajuan untuk admin. part: ktp (bawaan), selfie, front, left, atau right.
func (s *Identity) AdminKYCFile(ctx context.Context, adminID, id, part, ip string) (string, storage.File, error) {
	k, err := s.store.KYC(ctx, id)
	if err != nil {
		return "", storage.File{}, err
	}
	if k.FileDeletedAt != nil {
		return "", storage.File{}, ErrKYCFileDeleted
	}
	name, err := kycPart(k, part)
	if err != nil {
		return "", storage.File{}, err
	}
	// Pemilik membuka fotonya sendiri lewat /kyc/files; rute ini hanya untuk yang berhak memeriksa.
	if k.UserID == adminID {
		return "", storage.File{}, ErrNotAllowed
	}
	file, err := s.KYCFile(ctx, adminID, name, ip)
	return name, file, err
}

func kycPart(k models.KYC, part string) (string, error) {
	paths := kycPaths(k)
	i := slices.Index([]string{"ktp", "selfie", "front", "left", "right"}, cmp.Or(part, "ktp"))
	if i < 0 || i >= len(paths) {
		return "", ErrKYCFile
	}
	return path.Base(paths[i]), nil
}

// ArchivedKYCFile membuka arsip identitas, hanya oleh superadmin dan hanya untuk penyidikan polisi. Nomor laporan dan
// alasannya dicatat sebelum isinya dikirim.
func (s *Identity) ArchivedKYCFile(ctx context.Context, adminID, id string, in models.ArchiveRequest) (string, storage.File, error) {
	var none storage.File
	admin, err := s.store.ByID(ctx, adminID)
	if err != nil {
		return "", none, err
	}
	if admin.Role != models.RoleSuperadmin || admin.AdminGate(time.Now()) != "" {
		return "", none, ErrNotAllowed
	}
	in.CaseNumber, in.Reason = strings.TrimSpace(in.CaseNumber), strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(in.CaseNumber) < 3 || utf8.RuneCountInString(in.Reason) < 10 {
		return "", none, InvalidError{models.ArchiveRule}
	}
	k, err := s.store.KYC(ctx, id)
	if err != nil {
		return "", none, err
	}
	if k.FileDeletedAt != nil {
		return "", none, ErrKYCFileDeleted
	}
	name, err := kycPart(k, in.Part)
	if err != nil {
		return "", none, err
	}
	if err := s.store.LogKTPArchive(ctx, k.ID, adminID, in.IP, in.CaseNumber, in.Reason); err != nil {
		return "", none, err
	}
	file, err := s.cfg.Files.Open(ctx, name)
	if errors.Is(err, storage.ErrNotFound) {
		err = ErrKYCFile
	}
	return name, file, err
}

// purgeNow menghapus foto begitu disetujui. Kalau gagal, PurgeVerifiedFiles mengulanginya.
func (s *Identity) purgeNow(ctx context.Context, k models.KYC, adminID, ip string, wanted bool) models.KYC {
	if !wanted {
		return k
	}
	if err := s.purge(ctx, k, adminID, ip); err != nil {
		slog.Warn("foto identitas belum terhapus, akan diulang", "verification", k.ID, "err", err)
		return k
	}
	now := time.Now()
	k.FileDeletedAt, k.IDDocumentURL, k.SelfieWithIDURL, k.Photo360URL = &now, "", "", []string{}
	return k
}

func (s *Identity) purge(ctx context.Context, k models.KYC, adminID, ip string) error {
	for _, p := range kycPaths(k) {
		if p == "" {
			continue
		}
		if err := s.cfg.Files.Delete(ctx, path.Base(p)); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return err
		}
	}
	if err := s.store.MarkKYCPurged(ctx, k.ID); err != nil {
		return err
	}
	return s.store.LogKTPAccess(ctx, k.ID, adminID, models.KTPDelete, ip)
}

// PurgeVerifiedFiles menyelesaikan penghapusan yang tertunda, misalnya karena penyimpanan sedang tidak bisa dihubungi.
func (s *Identity) PurgeVerifiedFiles(ctx context.Context) {
	list, err := s.store.KYCToPurge(ctx)
	if err != nil {
		slog.Warn("daftar foto identitas yang akan dihapus tidak terbaca", "err", err)
		return
	}
	for _, k := range list {
		if err := s.purge(ctx, k, "", ""); err != nil {
			slog.Warn("foto identitas belum terhapus", "verification", k.ID, "err", err)
		}
	}
}

// ValidKYCStatus: kosong berarti tidak difilter.
func ValidKYCStatus(s string) bool {
	return slices.Contains([]string{"", models.KYCPending, models.KYCVerified, models.KYCRejected}, s)
}
