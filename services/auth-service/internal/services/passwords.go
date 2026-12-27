package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

const (
	resetTTL = time.Hour
	// Paling banyak 3 link beruntun per email, lalu satu tiap 10 menit, supaya kotak masuk orang lain tidak bisa dibanjiri.
	maxResets  = 3
	resetEvery = 10 * time.Minute
)

// ForgotPassword mengirim link atur ulang password. Hasilnya selalu sama dan pekerjaannya selesai di belakang layar, supaya
// jawaban maupun lamanya tidak menunjukkan email mana yang punya akun. Halaman admin dan halaman biasa tidak saling melayani.
func (a *Auth) ForgotPassword(ctx context.Context, email string, admin bool) {
	email = models.NormalizeLogin(email)
	if a.resets.blocked(email) {
		return
	}
	a.resets.add(email)
	go func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := a.sendReset(ctx, email, admin); err != nil {
			slog.Error("link atur ulang password gagal dikirim", "err", err)
		}
	}(context.WithoutCancel(ctx))
}

func (a *Auth) sendReset(ctx context.Context, email string, admin bool) error {
	u, err := a.users.ByLogin(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if u.Email != email || !u.IsActive || u.IsDeleted() || models.IsAdmin(u.Role) != admin {
		return nil
	}
	token := rand.Text()
	if err := a.users.CreatePasswordReset(ctx, u.ID, u.Email, hashToken(token), time.Now().Add(resetTTL)); err != nil {
		return err
	}
	// Token ditaruh setelah "#", jadi tidak ikut tercatat di log server saat link dibuka.
	return a.mail.SendNotification(u.Email, u.FullName, "Atur ulang password LockinSpace", fmt.Sprintf(
		"Ada permintaan mengganti password akunmu. Buat password baru lewat link ini (berlaku 1 jam, sekali pakai):\n%s/reset-password#%s\n\n"+
			"Kalau bukan kamu yang meminta, abaikan email ini. Password lamamu tetap berlaku.", a.cfg.PublicAppURL, token))
}

// ResetPassword mengganti password lewat link dari email. Semua sesi lama langsung tidak berlaku.
func (a *Auth) ResetPassword(ctx context.Context, token, password string) (models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}
	u, err := a.users.ResetPassword(ctx, hashToken(token), string(hash))
	if errors.Is(err, repository.ErrNotFound) {
		return u, ErrInvalidToken
	}
	if err != nil {
		return u, err
	}
	a.failures.clear(u.ID)
	go func() {
		if err := a.mail.SendNotification(u.Email, u.FullName, "Password LockinSpace kamu sudah diganti",
			"Password akunmu baru saja diganti lewat link di email. Semua perangkat lain sudah dikeluarkan.\n\n"+
				"Kalau bukan kamu yang menggantinya, segera minta link baru di halaman masuk dan hubungi kami lewat tiket bantuan."); err != nil {
			slog.Error("email password diganti gagal", "user_id", u.ID, "err", err)
		}
	}()
	return u, nil
}
