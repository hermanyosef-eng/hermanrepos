package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
)

// PIN transaksi: diminta sebelum membayar, menarik saldo, dan mengubah rekening. PIN yang benar ditukar dengan token pendek
// yang diperiksa service tujuan, jadi PIN-nya sendiri tidak pernah keluar dari auth-service.
const (
	purposePIN = "pin"
	typePIN    = "pin"
	pinTTL     = 2 * time.Minute

	maxPINFailures = 5
	pinLockout     = 15 * time.Minute
)

var (
	ErrPINNotSet = errors.New("PIN belum dibuat")
	ErrPINWrong  = errors.New("PIN salah")
	ErrPINLocked = errors.New("PIN terkunci")
	ErrPINWeak   = errors.New("PIN terlalu mudah ditebak")
)

// weakPIN: angka kembar semua, urut naik atau turun, pola berulang, atau pasangan kembar berurutan.
func weakPIN(pin string) bool {
	if len(pin) != 6 || strings.Trim(pin, "0123456789") != "" {
		return true
	}
	up, down := true, true
	for i := 1; i < len(pin); i++ {
		up = up && pin[i] == (pin[i-1]-'0'+1)%10+'0'
		down = down && pin[i-1] == (pin[i]-'0'+1)%10+'0'
	}
	repeats := pin[:2] == pin[2:4] && pin[2:4] == pin[4:] || pin[:3] == pin[3:]
	pairs := pin[0] == pin[1] && pin[2] == pin[3] && pin[4] == pin[5]
	return up || down || repeats || pairs
}

func (a *Auth) HasPIN(ctx context.Context, userID string) (bool, error) {
	hash, err := a.users.PINHash(ctx, userID)
	return hash != "", err
}

// RequestPINCode mengirim kode ke email pemilik akun untuk membuat atau mereset PIN.
func (a *Auth) RequestPINCode(ctx context.Context, userID string) (Challenge, error) {
	u, err := a.users.ByID(ctx, userID)
	if err != nil {
		return Challenge{}, err
	}
	return a.sendCode(ctx, u, models.ChannelEmail, purposePIN)
}

func (a *Auth) SetPIN(ctx context.Context, userID, challengeID, code, pin string) error {
	if weakPIN(pin) {
		return ErrPINWeak
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u, _, err := a.redeem(ctx, challengeID, code, purposePIN)
	if err != nil {
		return err
	}
	if u.ID != userID {
		return ErrOTPInvalid
	}
	if err := a.users.SetPIN(ctx, userID, string(hash)); err != nil {
		return err
	}
	a.pins.clear(userID)
	a.notify(u, "PIN transaksi LockinSpace diganti", "PIN transaksi akunmu baru saja dibuat atau diganti.\n\n"+
		"Kalau bukan kamu, segera ganti password dan hubungi kami lewat tiket bantuan.")
	return nil
}

// VerifyPIN mengembalikan token yang membuktikan PIN baru saja dimasukkan.
func (a *Auth) VerifyPIN(ctx context.Context, userID, pin string) (token string, expiresIn int, err error) {
	u, err := a.users.ByID(ctx, userID)
	if err != nil {
		return "", 0, err
	}
	hash, err := a.users.PINHash(ctx, userID)
	if err != nil {
		return "", 0, err
	}
	if hash == "" {
		return "", 0, ErrPINNotSet
	}
	// Dihitung sebelum dibandingkan, supaya tebakan paralel tidak lolos dari batas.
	if !a.pins.take(userID) {
		return "", 0, ErrPINLocked
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) != nil {
		return "", 0, ErrPINWrong
	}
	a.pins.clear(userID)
	token, err = a.sign(u, typePIN, pinTTL, "")
	return token, int(pinTTL.Seconds()), err
}
