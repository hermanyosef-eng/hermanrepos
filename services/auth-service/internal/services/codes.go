package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// Kode sekali pakai untuk akun yang belum punya sesi: masuk tanpa password, reset password, dan konfirmasi browser baru.
const (
	PurposeLogin  = "login"
	PurposeReset  = "reset"
	purposeDevice = "device"

	typeDevice = "device"
	// DeviceTTL: lama browser yang sudah lolos kode diingat.
	DeviceTTL = 30 * 24 * time.Hour

	maxCodes        = 5 // per akun per codeWindow
	codeWindow      = time.Hour
	codeResendAfter = time.Minute
)

// Challenge menunggu kode yang baru dikirim. Bentuknya sama untuk akun yang tidak ada, supaya tidak bisa dipakai mencari akun.
type Challenge struct {
	ID        string `json:"challenge_id"`
	ExpiresIn int    `json:"expires_in"`
	ResendIn  int    `json:"resend_in"`
}

// UseOTP memasang pengantar kode. deviceCheck menyalakan kode saat login password dari browser yang belum dikenali.
func (a *Auth) UseOTP(otp OTPProvider, deviceCheck bool) { a.otp, a.deviceCheck = otp, deviceCheck }

func challenge(id string) Challenge {
	return Challenge{id, int(otpTTL.Seconds()), int(codeResendAfter.Seconds())}
}

// fakeID berbentuk UUID, sama seperti ID kode sungguhan.
func fakeID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// RequestCode mengirim kode ke akun dengan username atau email itu. Jawabannya selalu berbentuk sama. Masuk tanpa password hanya
// untuk customer dan spaceowner lewat kontak yang sudah terverifikasi; reset password juga untuk admin lewat halamannya sendiri.
func (a *Auth) RequestCode(ctx context.Context, identifier, channel, purpose string, admin bool) (Challenge, error) {
	u, err := a.users.ByLogin(ctx, models.NormalizeLogin(identifier))
	if errors.Is(err, repository.ErrNotFound) {
		return challenge(fakeID()), nil
	}
	if err != nil {
		return Challenge{}, err
	}
	allowed := u.IsActive && !u.IsDeleted() && models.IsAdmin(u.Role) == admin
	switch {
	case channel == models.ChannelWhatsApp:
		allowed = allowed && u.Phone != nil && u.PhoneVerified && a.otp != nil && a.otp.PhoneChannel() != ""
	case purpose == PurposeLogin:
		// Email yang belum dikonfirmasi bisa saja didaftarkan orang lain, jadi belum boleh dipakai masuk.
		allowed = allowed && u.IsVerified
	}
	if purpose == PurposeLogin && admin {
		allowed = false
	}
	if !allowed {
		return challenge(fakeID()), nil
	}
	return a.sendCode(ctx, u, channel, purpose)
}

func (a *Auth) sendCode(ctx context.Context, u models.User, channel, purpose string) (Challenge, error) {
	// Kode yang baru saja dikirim dipakai lagi, supaya tombol yang ditekan dua kali tidak mengirim dua kode.
	last, err := a.users.LatestCode(ctx, u.ID, purpose)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return Challenge{}, err
	}
	limit := u.ID + ":" + purpose
	if err == nil && time.Since(last.CreatedAt) < codeResendAfter || a.codes.blocked(limit) {
		if last.ID == "" {
			return challenge(fakeID()), nil
		}
		return challenge(last.ID), nil
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return Challenge{}, err
	}
	code := fmt.Sprintf("%06d", n)
	id, err := a.users.CreateCode(ctx, models.AuthCode{UserID: u.ID, Purpose: purpose, Channel: channel,
		CodeHash: a.hashCode(u.ID, purpose, code), ExpiresAt: time.Now().Add(otpTTL)})
	if err != nil {
		return Challenge{}, err
	}
	a.codes.add(limit)
	// Di belakang layar, supaya lamanya jawaban tidak menunjukkan akun mana yang ada.
	go a.deliverCode(context.WithoutCancel(ctx), u, channel, code)
	return challenge(id), nil
}

func (a *Auth) deliverCode(ctx context.Context, u models.User, channel, code string) {
	if a.otp == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if a.cfg.Env == "development" {
		// Sengaja tidak lewat slog, supaya kodenya hanya tampil di stdout dan tidak masuk file log.
		fmt.Printf("kode OTP (development) %s %s: %s\n", channel, u.Email, code)
	}
	var err error
	if channel == models.ChannelWhatsApp && u.Phone != nil {
		err = a.otp.SendPhone(ctx, phoneDigits(*u.Phone), code)
	} else {
		err = a.otp.SendEmail(ctx, u.Email, u.FullName, code)
	}
	if err != nil {
		slog.Error("kode login gagal dikirim", "user_id", u.ID, "err", err)
	}
}

func (a *Auth) hashCode(userID, purpose, code string) string {
	mac := hmac.New(sha256.New, []byte(a.cfg.JWTSecret))
	mac.Write([]byte(strings.Join([]string{"authcode", userID, purpose, code}, "\x00")))
	return hex.EncodeToString(mac.Sum(nil))
}

// redeem memakai satu kode. Tiap tebakan dihitung sebelum dibandingkan, jadi tebakan paralel tetap terbatas.
func (a *Auth) redeem(ctx context.Context, id, code string, purposes ...string) (models.User, models.AuthCode, error) {
	c, err := a.users.AttemptCode(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return models.User{}, c, ErrOTPInvalid
	}
	if err != nil {
		return models.User{}, c, err
	}
	if c.Attempts > otpMaxAttempts {
		return models.User{}, c, ErrOTPLocked
	}
	ok := false
	for _, p := range purposes {
		ok = ok || c.Purpose == p
	}
	if !ok || !hmac.Equal([]byte(a.hashCode(c.UserID, c.Purpose, code)), []byte(c.CodeHash)) {
		return models.User{}, c, ErrOTPInvalid
	}
	u, err := a.users.ByID(ctx, c.UserID)
	if errors.Is(err, repository.ErrNotFound) || err == nil && !u.IsActive {
		return u, c, ErrOTPInvalid
	}
	if err != nil {
		return u, c, err
	}
	fresh, err := a.users.ConsumeCode(ctx, c.ID)
	if err == nil && !fresh {
		err = ErrOTPInvalid
	}
	return u, c, err
}

// VerifyCode menukar kode login atau kode browser baru dengan sesi.
func (a *Auth) VerifyCode(ctx context.Context, id, code string) (Session, error) {
	u, _, err := a.redeem(ctx, id, code, PurposeLogin, purposeDevice)
	if err != nil {
		return Session{}, err
	}
	a.failures.clear(u.ID)
	return a.session(ctx, u)
}

// ResetPasswordWithCode mengganti password. Semua sesi lama langsung tidak berlaku.
func (a *Auth) ResetPasswordWithCode(ctx context.Context, id, code, password string) (models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}
	u, c, err := a.redeem(ctx, id, code, PurposeReset)
	if err != nil {
		return u, err
	}
	if err := a.users.SetPassword(ctx, u.ID, string(hash)); err != nil {
		return u, err
	}
	// Kode yang sampai membuktikan email itu miliknya.
	if !u.IsVerified && c.Channel == models.ChannelEmail {
		if err := a.users.MarkVerified(ctx, u.ID, u.Email); err != nil {
			return u, err
		}
	}
	a.failures.clear(u.ID)
	a.notify(u, "Password LockinSpace kamu sudah diganti", "Password akunmu baru saja diganti dengan kode verifikasi. Semua perangkat lain sudah dikeluarkan.\n\n"+
		"Kalau bukan kamu yang menggantinya, segera minta kode baru di halaman masuk dan hubungi kami lewat tiket bantuan.")
	return u, nil
}

func (a *Auth) notify(u models.User, subject, body string) {
	go func() {
		if err := a.mail.SendNotification(u.Email, u.FullName, subject, body); err != nil {
			slog.Error("email pemberitahuan gagal", "user_id", u.ID, "err", err)
		}
	}()
}

// NotifyAdminLogin memberi tahu pemilik akun admin setiap kali akunnya dipakai masuk.
func (a *Auth) NotifyAdminLogin(u models.User, ip, userAgent string) {
	a.notify(u, "Login admin LockinSpace", fmt.Sprintf("Akun admin kamu baru saja dipakai masuk.\n\nWaktu: %s\nAlamat IP: %s\nBrowser: %.200s\n\n"+
		"Kalau bukan kamu, segera login lagi (sesi lain langsung keluar) lalu ganti password.", time.Now().UTC().Format("2006-01-02 15:04 UTC"), ip, userAgent))
}

// DeviceToken menandai browser yang sudah membuktikan pemiliknya. Gugur setelah password diganti.
func (a *Auth) DeviceToken(u models.User) (string, error) {
	return a.sign(u, typeDevice, DeviceTTL, "")
}

func (a *Auth) knownDevice(u models.User, token string) bool {
	cl, err := a.parse(token, typeDevice)
	return err == nil && cl.Subject == u.ID && !issuedBeforePasswordChange(cl, u)
}
