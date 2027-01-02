package services

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/storage"
)

// reauthWindow: akun tanpa password membuktikan dirinya dengan login yang baru saja dilakukan.
const reauthWindow = 10 * time.Minute

var (
	ErrActiveBookings = errors.New("masih ada booking aktif")
	ErrOpenPayout     = errors.New("masih ada payout yang diproses")
	ErrReauth         = errors.New("login terlalu lama")
)

// UseKYCFiles memberi tahu tempat foto identitas, supaya ikut terhapus bersama akunnya.
func (a *Auth) UseKYCFiles(files storage.Provider) { a.kycFiles = files }

// DeleteAccount menganonimkan akun pemilik token. Riwayat booking dan invoice tetap ada, tetapi tidak lagi memuat data pribadinya.
func (a *Auth) DeleteAccount(ctx context.Context, id, token, password string) error {
	u, err := a.users.ByID(ctx, id)
	if err != nil {
		return err
	}
	if models.IsAdmin(u.Role) {
		return ErrNotAllowed
	}
	if err := a.proveOwner(u, token, password); err != nil {
		return err
	}
	owed, err := a.obligations(ctx, id)
	if err != nil {
		return err
	}
	if owed.ActiveBookings > 0 {
		return ErrActiveBookings
	}
	if owed.OpenPayouts > 0 {
		return ErrOpenPayout
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// Dibaca sebelum barisnya dihapus; filenya menyusul sesudah akunnya benar-benar terhapus.
	files, err := a.users.PublicFiles(ctx, id)
	if err != nil {
		return err
	}
	// Space miliknya ikut disembunyikan, sama seperti saat akun dinonaktifkan admin.
	avatar, err := a.users.DeleteAccount(ctx, id, string(hash), func() error {
		if err := a.syncStatus(ctx, id, false); err != nil {
			return err
		}
		// Nama dan nomor khusus di space-nya dikosongkan.
		if err := internalCall(ctx, middleware.InternalToken(a.cfg.JWTSecret), http.MethodDelete, a.cfg.SpaceServiceURL+"/internal/users/"+id+"/personal", nil, nil); err != nil {
			return err
		}
		// Notifikasi di inbox-service ikut dihapus.
		return internalCall(ctx, middleware.InternalToken(a.cfg.JWTSecret), http.MethodDelete, a.cfg.InboxServiceURL+"/internal/users/"+id+"/notifications", nil, nil)
	})
	if err != nil {
		return err
	}
	a.deleteAvatarFile(ctx, avatar)
	for _, url := range files {
		if name := path.Base(url); talentImageRe.MatchString(name) {
			if err := a.files.Delete(context.WithoutCancel(ctx), name); err != nil && !errors.Is(err, storage.ErrNotFound) {
				slog.Warn("foto talent akun yang dihapus tidak terhapus", "err", err)
			}
		}
	}
	a.deleteKYCFiles(ctx, id)
	return nil
}

func (a *Auth) proveOwner(u models.User, token, password string) error {
	if u.PasswordHash == "" {
		cl, err := a.parse(token, typeAccess)
		if err != nil {
			return err
		}
		if cl.IssuedAt == nil || time.Since(cl.IssuedAt.Time) > reauthWindow {
			return ErrReauth
		}
		return nil
	}
	// Batasnya sama dengan login, supaya sesi yang tertinggal terbuka tidak bisa dipakai menebak password.
	if a.failures.blocked(u.ID) {
		return ErrThrottled
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		a.failures.add(u.ID)
		return ErrWrongPassword
	}
	return nil
}

// obligations gagal kalau booking-service tidak menjawab: tanpa jawabannya akun tidak boleh dihapus.
func (a *Auth) obligations(ctx context.Context, userID string) (out models.Obligations, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.BookingServiceURL+"/internal/users/"+userID+"/obligations", nil)
	if err != nil {
		return out, err
	}
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(a.cfg.JWTSecret))
	res, err := syncClient.Do(req)
	if err != nil {
		return out, fmt.Errorf("%w: %w", ErrSync, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return out, fmt.Errorf("%w: %s membalas %s", ErrSync, req.URL.Host, res.Status)
	}
	var body struct {
		Data *models.Obligations `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil || body.Data == nil {
		return out, fmt.Errorf("%w: jawaban booking-service tidak terbaca", ErrSync)
	}
	return *body.Data, nil
}

// deleteKYCFiles berjalan setelah akunnya terhapus. File yang gagal dihapus dicatat, karena barisnya sudah tidak ada.
func (a *Auth) deleteKYCFiles(ctx context.Context, userID string) {
	if a.kycFiles == nil {
		return
	}
	files, err := a.kycFiles.List(ctx, userID+"_")
	if err != nil {
		slog.Error("foto identitas akun yang dihapus tidak bisa dibaca", "user_id", userID, "err", err)
	}
	certificates, err := a.kycFiles.List(ctx, certificatePrefix(userID))
	if err != nil {
		slog.Error("file sertifikat akun yang dihapus tidak bisa dibaca", "user_id", userID, "err", err)
	}
	files = append(files, certificates...)
	for _, f := range files {
		if err := a.kycFiles.Delete(ctx, f.Name); err != nil && !errors.Is(err, storage.ErrNotFound) {
			slog.Error("foto identitas akun yang dihapus belum terhapus", "file", f.Name, "err", err)
		}
	}
}
