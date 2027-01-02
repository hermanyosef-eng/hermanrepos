package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/security"
	"lockinspace/auth-service/internal/storage"
)

const (
	otpTTL         = 5 * time.Minute
	otpMaxAttempts = 5
	publishTimeout = 10 * time.Second
)

var (
	ErrOTPInvalid       = errors.New("kode salah")
	ErrOTPExpired       = errors.New("kode kedaluwarsa")
	ErrOTPLocked        = errors.New("terlalu banyak percobaan")
	ErrAlreadyVerified  = errors.New("sudah terverifikasi")
	ErrPhoneMissing     = errors.New("nomor telepon belum diisi")
	ErrChannelInactive  = errors.New("kanal pengiriman belum tersedia")
	ErrDelivery         = errors.New("kode gagal dikirim")
	ErrKYCNotRequired   = errors.New("superadmin tidak perlu KYC")
	ErrKYCFile          = errors.New("file KYC tidak ditemukan")
	ErrKYCArchived      = errors.New("foto identitas sudah diarsipkan")
	ErrKYCFileDeleted   = errors.New("foto identitas sudah dihapus")
	ErrKYCTooManyFiles  = errors.New("terlalu banyak file KYC yang belum dikirim")
	ErrBankUnknown      = errors.New("bank tidak dikenal")
	ErrProfileCompleted = errors.New("profil sudah lengkap")
)

// IdentityStore menyimpan OTP, KYC, dan rekening. Implementasinya repository.Users.
type IdentityStore interface {
	ByID(ctx context.Context, id string) (models.User, error)

	CreateOTP(ctx context.Context, o models.OTP) (id string, err error)
	DeleteOTP(ctx context.Context, id string) error
	LatestOTP(ctx context.Context, userID, channel string) (models.OTP, error)
	AttemptOTP(ctx context.Context, id string) (attempts int, err error)
	ConfirmOTP(ctx context.Context, o models.OTP) (models.User, error)

	CreateKYC(ctx context.Context, k models.KYC, phone string, phoneUnchanged bool) (models.KYC, error)
	KYCByUser(ctx context.Context, userID string) ([]models.KYC, error)
	KYC(ctx context.Context, id string) (models.KYC, error)
	KYCQueue(ctx context.Context, status string) ([]models.KYCReview, error)
	LogKTPAccess(ctx context.Context, id, adminID, action, ip string) error
	LogKTPArchive(ctx context.Context, id, adminID, ip, caseNumber, reason string) error
	KYCToPurge(ctx context.Context) ([]models.KYC, error)
	MarkKYCPurged(ctx context.Context, id string) error
	UnprotectedKYC(ctx context.Context) ([]models.KYC, error)
	ProtectKYC(ctx context.Context, k models.KYC) error
	ReviewKYC(ctx context.Context, id, reviewerID string, d models.KYCDecision) (models.KYC, error)

	Banks(ctx context.Context, country string) ([]models.Bank, error)
	Bank(ctx context.Context, code string) (models.Bank, error)
	LinkBankAccount(ctx context.Context, userID string, b models.BankAccount) (models.BankAccount, error)
	BankAccounts(ctx context.Context, userID string) ([]models.BankAccount, error)
	DeleteBankAccount(ctx context.Context, userID, id string) error
}

// IdentityConfig: Dev menyalakan log kode OTP.
type IdentityConfig struct {
	Secret string
	Files  storage.Provider // privat, terpisah dari file yang disajikan /media
	Dev    bool
	// AutoVerify meloloskan pengajuan KYC begitu dikirim, tanpa diperiksa admin.
	AutoVerify bool
	OCR        OCRProvider // nil: formulir diisi sendiri
	Keys          security.Keys // enkripsi dan hash nomor identitas
	PurgeVerified bool          // hapus foto sesudah disetujui
}

// Identity mengurus verifikasi email dan WhatsApp, KYC, dan rekening bank.
type Identity struct {
	cfg      IdentityConfig
	store    IdentityStore
	bus      Publisher
	otp      OTPProvider
	payments PaymentProvider
	ocrUses  *throttle // bacaan OCR per user
}

func NewIdentity(cfg IdentityConfig, store IdentityStore, bus Publisher, otp OTPProvider, payments PaymentProvider) *Identity {
	return &Identity{cfg, store, bus, otp, payments, newThrottle(ocrPerHour, time.Hour)}
}

// OTPSent memberi tahu client kapan kode habis dan kapan boleh meminta lagi.
type OTPSent struct {
	Channel   string `json:"channel"`
	ExpiresIn int    `json:"expires_in"`
	ResendIn  int    `json:"resend_in"`
}

// SendOTP mengirim kode 6 digit ke email atau nomor WhatsApp yang tersimpan di akun.
func (s *Identity) SendOTP(ctx context.Context, userID, channel string) (OTPSent, error) {
	u, err := s.store.ByID(ctx, userID)
	if err != nil {
		return OTPSent{}, err
	}
	target, event := u.Email, events.OTPEmail
	verified := u.IsVerified
	if channel == models.ChannelWhatsApp {
		if u.Phone == nil {
			return OTPSent{}, ErrPhoneMissing
		}
		if s.otp.PhoneChannel() == "" { // Lebih baik ditolak daripada mengaku terkirim.
			return OTPSent{}, ErrChannelInactive
		}
		target, event, verified = *u.Phone, events.OTPWhatsApp, u.PhoneVerified
	}
	if verified {
		return OTPSent{}, ErrAlreadyVerified
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return OTPSent{}, err
	}
	code := fmt.Sprintf("%06d", n)
	o := models.OTP{UserID: userID, Channel: channel, Target: target, ExpiresAt: time.Now().Add(otpTTL)}
	o.CodeHash = s.hashOTP(o, code)
	id, err := s.store.CreateOTP(ctx, o)
	if err != nil {
		return OTPSent{}, err
	}
	pctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	if err := s.bus.Publish(pctx, event, events.OTP{Target: target, Name: u.FullName, Code: code, ExpiresAt: o.ExpiresAt}); err != nil {
		return OTPSent{}, errors.Join(ErrDelivery, err, s.store.DeleteOTP(context.WithoutCancel(ctx), id))
	}
	if s.cfg.Dev {
		// Sengaja tidak lewat slog, supaya kodenya hanya tampil di stdout dan tidak masuk file log.
		fmt.Printf("kode OTP (development) %s %s: %s\n", channel, target, code)
	}
	return OTPSent{channel, int(otpTTL.Seconds()), int(repository.OTPCooldown.Seconds())}, nil
}

// hashOTP mengikat kode ke user, kanal, dan tujuannya. HMAC dipakai karena SHA-256 biasa untuk 6 digit mudah dibalik.
func (s *Identity) hashOTP(o models.OTP, code string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.Secret))
	mac.Write([]byte(strings.Join([]string{"otp", o.UserID, o.Channel, o.Target, code}, "\x00")))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyOTP memeriksa kode terakhir yang dikirim di kanal itu.
func (s *Identity) VerifyOTP(ctx context.Context, userID, channel, code string) (models.User, error) {
	o, err := s.store.LatestOTP(ctx, userID, channel)
	if errors.Is(err, repository.ErrNotFound) {
		return models.User{}, ErrOTPInvalid
	}
	if err != nil {
		return models.User{}, err
	}
	if o.VerifiedAt != nil || !time.Now().Before(o.ExpiresAt) {
		return models.User{}, ErrOTPExpired
	}
	attempts, err := s.store.AttemptOTP(ctx, o.ID)
	if err != nil {
		return models.User{}, err
	}
	if attempts > otpMaxAttempts {
		return models.User{}, ErrOTPLocked
	}
	if !hmac.Equal([]byte(s.hashOTP(o, code)), []byte(o.CodeHash)) {
		return models.User{}, ErrOTPInvalid
	}
	u, err := s.store.ConfirmOTP(ctx, o)
	if errors.Is(err, repository.ErrNotFound) { // Email atau nomornya sudah diganti sejak kode dikirim.
		return u, ErrOTPExpired
	}
	return u, err
}

// OTPEvents adalah event yang diproses HandleOTP.
var OTPEvents = []string{events.OTPEmail, events.OTPWhatsApp}

// HandleOTP mengantar kode ke tujuannya. Kode yang keburu kedaluwarsa di antrean tidak dikirim.
func (s *Identity) HandleOTP(ctx context.Context, e events.Event) error {
	var o events.OTP
	if err := json.Unmarshal(e.Data, &o); err != nil {
		return err
	}
	if !time.Now().Before(o.ExpiresAt) {
		return nil
	}
	if e.Type == events.OTPWhatsApp {
		return s.otp.SendPhone(ctx, phoneDigits(o.Target), o.Code)
	}
	return s.otp.SendEmail(ctx, o.Target, o.Name, o.Code)
}

// phoneDigits mengubah nomor menjadi format internasional tanpa tanda baca: 0812 3456 7890 di Indonesia menjadi 6281234567890.
func phoneDigits(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, phone)
	if local, ok := strings.CutPrefix(digits, "0"); ok {
		home, _ := config.CountryByCode(models.HomeCountry())
		return strings.TrimPrefix(home.Phone.Prefix, "+") + local
	}
	return digits
}

// publish berjalan di belakang: RabbitMQ yang mati tidak boleh menggagalkan data yang sudah tersimpan.
func (s *Identity) publish(eventType string, data any) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
		defer cancel()
		if err := s.bus.Publish(ctx, eventType, data); err != nil {
			slog.Error("event gagal dikirim", "event", eventType, "err", err)
		}
	}()
}
