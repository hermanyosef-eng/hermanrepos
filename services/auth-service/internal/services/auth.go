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
	// Kemampuan mitra, untuk penjaga rute di service lain.
	Capabilities []string `json:"partner_capabilities,omitempty"`
	// Hanya diisi di token verifikasi, supaya link untuk email lama tidak mengesahkan email baru.
	Email string `json:"email,omitempty"`
	// Hanya diisi di token OAuth. Challenge adalah hash rahasia milik browser yang memulai login.
	Provider  string `json:"provider,omitempty"`
	Challenge string `json:"challenge,omitempty"`
	// ID sesi, hanya untuk admin. Harus sama dengan active_session di database.
	SessionID string `json:"sid,omitempty"`
	// Waktu login (detik Unix). Diteruskan saat refresh, supaya sesi customer dan spaceowner tidak bisa diperpanjang terus.
	AuthTime int64 `json:"auth_time,omitempty"`
	// "Ingat saya" dicentang saat login.
	Remember bool `json:"remember,omitempty"`
	jwt.RegisteredClaims
}

type Session struct {
	AccessToken  string      `json:"access_token,omitempty"` // kosong untuk browser, yang memakai cookie HttpOnly
	RefreshToken string      `json:"refresh_token,omitempty"`
	ExpiresIn    int         `json:"expires_in"`
	User         models.User `json:"user"`
	// Challenge terisi berarti belum ada sesi: kode dari email harus dimasukkan dulu.
	Challenge *Challenge `json:"-"`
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
	otp         OTPProvider
	deviceCheck bool // password dari browser baru masih meminta kode
	codes     *throttle // kode login dan reset per akun
	pins      *throttle // tebakan PIN per akun
}

// ErrSessionReplaced: admin sudah login di perangkat lain. Tetap dihitung token tidak berlaku.
var ErrSessionReplaced = fmt.Errorf("sesi digantikan login lain: %w", ErrInvalidToken)

// ErrSessionIdle: sesi admin terlalu lama tanpa aktivitas.
var ErrSessionIdle = fmt.Errorf("sesi admin idle: %w", ErrInvalidToken)

const defaultAdminIdle = 15 * time.Minute

// Cookie mengembalikan atribut cookie login yang berbeda per environment.
func (a *Auth) Cookie() (domain string, secure bool) {
	return a.cfg.CookieDomain, a.cfg.Env == "production"
}

func NewAuth(cfg config.Config, users Store, sender Mailer, files storage.Provider) (*Auth, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy"), bcrypt.DefaultCost)
	return &Auth{cfg: cfg, users: users, mail: sender, files: files, oauth: oauthProviders(cfg), dummyHash: dummy, failures: newThrottle(maxLoginFailures, loginLockout),
		codes: newThrottle(maxCodes, codeWindow), pins: newThrottle(maxPINFailures, pinLockout)}, err
}

func (a *Auth) SeedAdmin(ctx context.Context) error {
	found, err := a.users.HasSuperadmin(ctx)
	if err != nil {
		return err
	}
	// Superadmin hanya satu: mengganti ADMIN_SEED_EMAIL tidak boleh membuat akun kedua.
	if found {
		if a.cfg.SuperadminReset {
			return a.recoverSuperadmin(ctx)
		}
		return nil
	}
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
	return a.session(ctx, u)
}

func (a *Auth) sendVerification(u models.User) error {
	token, err := a.sign(u, typeVerify, verifyTTL, "")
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
// Login: device adalah token browser yang pernah lolos kode. Tanpa token itu sesinya belum diberikan kalau deviceCheck menyala.
func (a *Auth) Login(ctx context.Context, login, password string, admin bool, device ...string) (Session, error) {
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
	if err != nil || !match {
		a.failures.add(account)
		return Session{}, ErrInvalidCredentials
	}
	// Pintu yang salah dijawab sama, tetapi tidak dihitung: passwordnya benar.
	if models.IsAdmin(u.Role) != admin {
		return Session{}, ErrInvalidCredentials
	}
	a.failures.clear(account)
	if !u.IsActive { // Diperiksa setelah password cocok, supaya status akun tidak bocor ke orang lain.
		return Session{}, ErrInactive
	}
	if a.deviceCheck && !admin && (len(device) == 0 || !a.knownDevice(u, device[0])) {
		c, err := a.sendCode(ctx, u, models.ChannelEmail, purposeDevice)
		return Session{Challenge: &c}, err
	}
	return a.session(ctx, u)
}

func (a *Auth) Refresh(ctx context.Context, token string) (Session, error) {
	u, cl, err := a.userFromToken(ctx, token, typeRefresh)
	if err != nil {
		return Session{}, err
	}
	if issuedBeforePasswordChange(cl, u) {
		return Session{}, ErrInvalidToken
	}
	login := cl.AuthTime
	if login == 0 && cl.IssuedAt != nil { // token dari sebelum auth_time ada
		login = cl.IssuedAt.Unix()
	}
	return a.tokens(u, cl.SessionID, time.Unix(login, 0), cl.Remember) // sesi yang sama diteruskan, bukan login baru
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
	// Admin sudah login di tempat lain.
	if err == nil && typ != typeVerify && models.IsAdmin(u.Role) && cl.SessionID != u.ActiveSession {
		return u, cl, ErrSessionReplaced
	}
	if err == nil && typ != typeVerify && typ != typeDevice && models.IsAdmin(u.Role) && u.SessionSeenAt != nil &&
		time.Since(*u.SessionSeenAt) > cmp.Or(a.cfg.AdminIdle, defaultAdminIdle) {
		return u, cl, ErrSessionIdle
	}
	return u, cl, err
}

// session memulai login baru. Untuk admin, login ini menggantikan sesi di perangkat lain.
func (a *Auth) session(ctx context.Context, u models.User) (Session, error) {
	sid := ""
	if models.IsAdmin(u.Role) {
		sid = rand.Text()
		if err := a.users.SetActiveSession(ctx, u.ID, sid); err != nil {
			return Session{}, err
		}
	}
	remember, _ := ctx.Value(rememberKey{}).(bool)
	return a.tokens(u, sid, time.Now(), remember)
}

type rememberKey struct{}

// WithRemember menandai login dengan "Ingat saya". Tidak berpengaruh pada admin.
func WithRemember(ctx context.Context, remember bool) context.Context {
	return context.WithValue(ctx, rememberKey{}, remember)
}

// tokens: customer dan spaceowner harus login lagi JWT_EXPIRES_IN (24 jam) setelah login, atau SESSION_REMEMBER_TTL
// (30 hari) dengan "Ingat saya", termasuk lewat refresh token.
func (a *Auth) tokens(u models.User, sid string, login time.Time, remember bool) (Session, error) {
	accessTTL, refreshTTL := a.cfg.AccessTTL, a.cfg.RefreshTTL
	remember = remember && !models.IsAdmin(u.Role) && a.cfg.RememberTTL > 0
	if maxAge := a.cfg.AccessTTL; !models.IsAdmin(u.Role) && maxAge > 0 {
		if remember {
			maxAge = a.cfg.RememberTTL
		}
		left := time.Until(login.Add(maxAge))
		if left <= 0 {
			return Session{}, ErrInvalidToken
		}
		// Browser hanya memegang access token (di cookie), jadi "Ingat saya" memperpanjang token itu.
		if remember {
			accessTTL, refreshTTL = left, left
		} else {
			accessTTL, refreshTTL = min(accessTTL, left), min(refreshTTL, left)
		}
	}
	access, err := a.signSession(u, typeAccess, accessTTL, sid, remember, login)
	if err != nil {
		return Session{}, err
	}
	refresh, err := a.signSession(u, typeRefresh, refreshTTL, sid, remember, login)
	u.Capabilities = u.PartnerCapabilities()
	return Session{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(accessTTL.Seconds()), User: u}, err
}

func (a *Auth) sign(u models.User, typ string, ttl time.Duration, sid string) (string, error) {
	return a.signSession(u, typ, ttl, sid, false, time.Time{})
}

func (a *Auth) signSession(u models.User, typ string, ttl time.Duration, sid string, remember bool, login time.Time) (string, error) {
	now := time.Now()
	email := ""
	if typ == typeVerify {
		email = u.Email
	}
	var authTime int64
	if !login.IsZero() {
		authTime = login.Unix()
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{AuthTime: authTime, Remember: remember, Role: u.Role, Type: typ, IsSpaceowner: u.IsSpaceowner, Capabilities: u.PartnerCapabilities(), Email: email, SessionID: sid,
		RegisteredClaims: jwt.RegisteredClaims{
			// ID membuat dua token yang terbit di detik yang sama tetap berbeda, jadi mencabut satu tidak mencabut yang lain.
			ID: rand.Text(), Subject: u.ID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		}}).SignedString([]byte(a.cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("menandatangani token: %w", err)
	}
	return s, nil
}

// recoverSuperadmin adalah jalan masuk darurat: hanya yang menguasai .env dan bisa me-restart service yang bisa memakainya.
func (a *Auth) recoverSuperadmin(ctx context.Context) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(a.cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u, err := a.users.RecoverSuperadmin(ctx, models.NormalizeLogin(a.cfg.AdminEmail), string(hash))
	if err != nil {
		return fmt.Errorf("pemulihan superadmin gagal: %w", err)
	}
	a.failures.clear(u.ID)
	slog.Warn("password superadmin DIPULIHKAN dari ADMIN_SEED_PASSWORD; kembalikan SUPERADMIN_RESET=false supaya tidak terulang di restart berikutnya", "user_id", u.ID)
	a.notify(u, "Password superadmin dipulihkan", "Password akun superadmin baru saja dipulihkan lewat konfigurasi server, dan semua sesi lama dikeluarkan.\n\n"+
		"Kalau bukan timmu yang melakukannya, segera periksa akses ke server.")
	return nil
}

// Activity memperpanjang sesi admin. Dipanggil browser saat user benar-benar memakai halamannya, bukan oleh pengecekan berkala.
func (a *Auth) Activity(ctx context.Context, token string) error {
	u, cl, err := a.userFromToken(ctx, token, typeAccess)
	if err != nil || !models.IsAdmin(u.Role) {
		return err
	}
	return a.users.TouchSession(ctx, u.ID, cl.SessionID)
}
