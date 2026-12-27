// Package services berisi logika registrasi, login, dan token.
package services

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/storage"
)

var (
	ErrInvalidCredentials = errors.New("username/email atau password salah")
	ErrInvalidToken       = errors.New("token tidak valid")
	ErrInactive           = errors.New("akun dinonaktifkan")
)

const (
	typeAccess  = "access"
	typeRefresh = "refresh"
	typeVerify  = "verify"
	verifyTTL   = 24 * time.Hour
)

type Claims struct {
	Role string `json:"role"`
	Type string `json:"typ"`
	// Memberi akses ke fitur pemilik space, terpisah dari role.
	IsSpaceowner bool `json:"is_spaceowner,omitempty"`
	// Hanya diisi di token verifikasi, supaya link untuk email lama tidak mengesahkan email baru.
	Email string `json:"email,omitempty"`
	// Hanya diisi di token OAuth. Challenge adalah hash rahasia milik browser yang memulai login.
	Provider  string `json:"provider,omitempty"`
	Challenge string `json:"challenge,omitempty"`
	// LoginAt (detik Unix) tidak berubah saat sesi diperpanjang, jadi satu login tetap punya batas umur. Lihat Renew.
	LoginAt int64 `json:"login_at,omitempty"`
	jwt.RegisteredClaims
}

type Session struct {
	AccessToken  string      `json:"access_token,omitempty"` // kosong untuk browser, yang memakai cookie HttpOnly
	RefreshToken string      `json:"refresh_token,omitempty"`
	ExpiresIn    int         `json:"expires_in"`
	User         models.User `json:"user"`
}

type Auth struct {
	cfg      config.Config
	users    Store
	mail     Mailer
	files    storage.Provider // foto profil
	kycFiles storage.Provider // hanya untuk menghapus foto milik akun yang dihapus
	oauth    map[string]*oauthProvider
	// Dibandingkan saat akun tidak ditemukan supaya waktu respons tidak membocorkan akun terdaftar.
	dummyHash []byte
	failures  *throttle // login gagal per akun
	resets    *throttle // link atur ulang password per email
}

// Cookie mengembalikan atribut cookie login yang berbeda per environment.
func (a *Auth) Cookie() (domain string, secure bool) {
	return a.cfg.CookieDomain, a.cfg.Env == "production"
}

func NewAuth(cfg config.Config, users Store, sender Mailer, files storage.Provider) (*Auth, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy"), bcrypt.DefaultCost)
	return &Auth{cfg: cfg, users: users, mail: sender, files: files, oauth: oauthProviders(cfg), dummyHash: dummy, failures: newThrottle(maxLoginFailures, time.Minute),
		resets: newThrottle(maxResets, resetEvery)}, err
}

func (a *Auth) SeedAdmin(ctx context.Context) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(a.cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	created, err := a.users.SeedAccount(ctx, models.SeedAccount{
		FullName: "LockinSpace Admin", Email: models.NormalizeLogin(a.cfg.AdminEmail), Role: models.RoleSuperadmin,
	}, string(hash))
	if created {
		slog.Info("akun admin dibuat dari ADMIN_SEED_EMAIL")
	}
	return err
}

func (a *Auth) Register(ctx context.Context, in models.RegisterInput) (Session, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, err
	}
	u, err := a.users.Create(ctx, in, string(hash))
	if err != nil {
		return Session{}, err
	}
	if err := a.sendVerification(u); err != nil {
		return Session{}, err
	}
	return a.session(u)
}

func (a *Auth) sendVerification(u models.User) error {
	token, err := a.sign(u, typeVerify, verifyTTL)
	if err != nil {
		return err
	}
	link := a.cfg.PublicAPIURL + "/auth/verify-email?token=" + url.QueryEscape(token)
	go func() { // SMTP lambat atau mati tidak boleh menggagalkan request.
		if err := a.mail.SendVerification(u.Email, u.FullName, link); err != nil {
			slog.Error("gagal mengirim email verifikasi", "user_id", u.ID, "err", err)
		}
	}()
	return nil
}

// Login memisahkan pintu masuk admin dan user biasa; ketidakcocokan dibalas sama seperti password salah.
func (a *Auth) Login(ctx context.Context, login, password string, admin bool) (Session, error) {
	u, err := a.users.ByLogin(ctx, models.NormalizeLogin(login))
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return Session{}, err
	}
	// Username dan email milik akun yang sama berbagi satu batas. Akun yang tidak ada juga dibatasi, supaya jawabannya sama.
	account := cmp.Or(u.ID, "?"+models.NormalizeLogin(login))
	if a.failures.blocked(account) {
		return Session{}, ErrThrottled
	}
	hash := []byte(u.PasswordHash)
	if err != nil || len(hash) == 0 { // Akun Google/Apple tidak punya password.
		hash = a.dummyHash
	}
	match := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	if err != nil || !match || models.IsAdmin(u.Role) != admin {
		a.failures.add(account)
		return Session{}, ErrInvalidCredentials
	}
	if !u.IsActive { // Diperiksa setelah password cocok, supaya status akun tidak bocor ke orang lain.
		return Session{}, ErrInactive
	}
	return a.session(u)
}

func (a *Auth) Refresh(ctx context.Context, token string) (Session, error) {
	u, cl, err := a.userFromToken(ctx, token, typeRefresh)
	if err != nil {
		return Session{}, err
	}
	if issuedBeforePasswordChange(cl, u) {
		return Session{}, ErrInvalidToken
	}
	return a.session(u)
}

// Renew memperpanjang access token superadmin yang sedang bekerja, supaya penjaga sistem tidak keluar sendiri di tengah pekerjaan.
// Paling lama RefreshTTL sejak login; setelah itu, dan setelah logout atau ganti password, harus login lagi.
func (a *Auth) Renew(ctx context.Context, token string) (Session, error) {
	u, cl, err := a.userFromToken(ctx, token, typeAccess)
	if err != nil {
		return Session{}, err
	}
	if cl.Role != u.Role || issuedBeforePasswordChange(cl, u) {
		return Session{}, ErrInvalidToken
	}
	if u.Role != models.RoleSuperadmin {
		return Session{}, ErrNotAllowed
	}
	login := cl.LoginAt
	if login == 0 && cl.IssuedAt != nil { // Token dari sebelum ada LoginAt.
		login = cl.IssuedAt.Unix()
	}
	ttl := min(a.cfg.AccessTTL, time.Until(time.Unix(login, 0).Add(a.cfg.RefreshTTL)))
	if ttl <= 0 {
		return Session{}, ErrInvalidToken
	}
	access, err := a.signSince(u, typeAccess, ttl, login)
	return Session{AccessToken: access, ExpiresIn: int(ttl.Seconds()), User: u}, err
}

func issuedBeforePasswordChange(cl Claims, u models.User) bool {
	t := u.PasswordChangedAt
	// Waktu terbit token hanya sampai detik, jadi pembandingnya dibulatkan juga.
	return t != nil && (cl.IssuedAt == nil || cl.IssuedAt.Before(t.Truncate(time.Second)))
}

func (a *Auth) VerifyEmail(ctx context.Context, token string) error {
	u, cl, err := a.userFromToken(ctx, token, typeVerify)
	if err != nil {
		return err
	}
	if cl.Email != u.Email {
		return ErrInvalidToken
	}
	return a.users.MarkVerified(ctx, u.ID, cl.Email)
}

func (a *Auth) User(ctx context.Context, id string) (models.User, error) { return a.users.ByID(ctx, id) }

func (a *Auth) parse(raw, typ string) (Claims, error) {
	var cl Claims
	_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return []byte(a.cfg.JWTSecret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || cl.Type != typ {
		return cl, ErrInvalidToken
	}
	return cl, nil
}

func (a *Auth) userFromToken(ctx context.Context, raw, typ string) (models.User, Claims, error) {
	cl, err := a.parse(raw, typ)
	if err != nil {
		return models.User{}, cl, err
	}
	if typ != typeVerify { // Token verifikasi email tidak ikut dicabut saat logout.
		if revoked, err := a.users.TokenRevoked(ctx, hashToken(raw)); err != nil {
			return models.User{}, cl, err
		} else if revoked {
			return models.User{}, cl, ErrInvalidToken
		}
	}
	u, err := a.users.ByID(ctx, cl.Subject)
	if errors.Is(err, repository.ErrNotFound) || (err == nil && !u.IsActive) {
		return u, cl, ErrInvalidToken
	}
	return u, cl, err
}

func (a *Auth) session(u models.User) (Session, error) {
	access, err := a.sign(u, typeAccess, a.cfg.AccessTTL)
	if err != nil {
		return Session{}, err
	}
	refresh, err := a.sign(u, typeRefresh, a.cfg.RefreshTTL)
	return Session{access, refresh, int(a.cfg.AccessTTL.Seconds()), u}, err
}

func (a *Auth) sign(u models.User, typ string, ttl time.Duration) (string, error) {
	return a.signSince(u, typ, ttl, time.Now().Unix())
}

func (a *Auth) signSince(u models.User, typ string, ttl time.Duration, login int64) (string, error) {
	now := time.Now()
	email := ""
	if typ == typeVerify {
		email = u.Email
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{Role: u.Role, Type: typ, IsSpaceowner: u.IsSpaceowner, Email: email, LoginAt: login,
		RegisteredClaims: jwt.RegisteredClaims{
			// ID membuat dua token yang terbit di detik yang sama tetap berbeda, jadi mencabut satu tidak mencabut yang lain.
			ID: rand.Text(), Subject: u.ID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		}}).SignedString([]byte(a.cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("menandatangani token: %w", err)
	}
	return s, nil
}
