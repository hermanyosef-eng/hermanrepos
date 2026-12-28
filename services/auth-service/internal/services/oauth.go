package services

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

const (
	typeOAuthState = "oauth_state"
	typeOAuthCode  = "oauth_code"
	oauthStateTTL  = 10 * time.Minute
	oauthCodeTTL   = time.Minute
)

var (
	ErrOAuthUnavailable = errors.New("login provider belum dikonfigurasi")
	ErrOAuthFailed      = errors.New("login provider gagal")
	// ErrOAuthTaken: email-nya dipakai akun yang tidak boleh dihubungkan otomatis.
	ErrOAuthTaken = errors.New("email sudah dipakai akun lain")
)

var challengeRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

type oauthProvider struct {
	name   string
	client config.OAuthClient

	authURL, tokenURL, issuer, scope string

	extra map[string]string
}

func oauthProviders(c config.Config) map[string]*oauthProvider {
	return map[string]*oauthProvider{
		"google": {name: "google", client: c.Google, issuer: "https://accounts.google.com", scope: "openid email profile",
			authURL: "https://accounts.google.com/o/oauth2/v2/auth", tokenURL: "https://oauth2.googleapis.com/token",
			extra: map[string]string{"prompt": "select_account"}},
		// Apple mewajibkan form_post kalau nama dan email diminta.
		"apple": {name: "apple", client: c.Apple, issuer: "https://appleid.apple.com", scope: "name email",
			authURL: "https://appleid.apple.com/auth/authorize", tokenURL: "https://appleid.apple.com/auth/token",
			extra: map[string]string{"response_mode": "form_post"}},
	}
}

// OAuthProfile adalah identitas dari provider. EmailVerified harus true sebelum email-nya dipercaya.
type OAuthProfile struct {
	Subject, Email, Name string
	EmailVerified        bool
}

// oauthMode: provider tanpa client ID memakai halaman simulasi di development, dan tidak tersedia di tempat lain.
func (a *Auth) oauthMode(provider string) (p *oauthProvider, mock bool, err error) {
	p, ok := a.oauth[provider]
	if !ok {
		return nil, false, ErrOAuthUnavailable
	}
	if p.client.ID != "" && p.client.Secret != "" {
		return p, false, nil
	}
	if a.cfg.Env != "development" {
		return nil, false, ErrOAuthUnavailable
	}
	return p, true, nil
}

func (a *Auth) oauthCallback(provider string) string {
	return strings.TrimRight(a.cfg.PublicAPIURL, "/") + "/auth/oauth/" + provider + "/callback"
}

// OAuthStart mengembalikan alamat halaman login provider. challenge adalah SHA-256 dari rahasia acak milik browser yang memulai login;
// sesi hanya bisa diambil browser yang masih memegang rahasianya, jadi link callback milik orang lain tidak berguna.
func (a *Auth) OAuthStart(provider, challenge string) (string, error) {
	p, mock, err := a.oauthMode(provider)
	if err != nil {
		return "", err
	}
	if !challengeRe.MatchString(challenge) {
		return "", ErrOAuthFailed
	}
	state, err := a.signClaims(Claims{Type: typeOAuthState, Provider: provider, Challenge: challenge}, "", oauthStateTTL)
	if err != nil {
		return "", err
	}
	if mock {
		return strings.TrimSuffix(a.oauthCallback(provider), "callback") + "mock?state=" + url.QueryEscape(state), nil
	}
	q := url.Values{"client_id": {p.client.ID}, "redirect_uri": {a.oauthCallback(provider)}, "response_type": {"code"},
		"scope": {p.scope}, "state": {state}, "nonce": {challenge}}
	for k, v := range p.extra {
		q.Set(k, v)
	}
	return p.authURL + "?" + q.Encode(), nil
}

// OAuthMock memastikan halaman simulasi memang boleh dibuka.
func (a *Auth) OAuthMock(provider string) bool {
	_, mock, err := a.oauthMode(provider)
	return err == nil && mock
}

// OAuthCallback adalah jawaban provider. Mock hanya dibaca saat provider itu memakai simulasi.
type OAuthCallback struct {
	State, Code string
	Name        string // Apple mengirim nama di form, hanya saat login pertama.
	Mock        OAuthProfile
}

// OAuthFinish memproses jawaban provider dan mengembalikan kode sekali pakai untuk ditukar frontend dengan sesi.
func (a *Auth) OAuthFinish(ctx context.Context, provider string, in OAuthCallback) (string, error) {
	p, mock, err := a.oauthMode(provider)
	if err != nil {
		return "", err
	}
	state, err := a.parse(in.State, typeOAuthState)
	if err != nil || state.Provider != provider {
		return "", ErrOAuthFailed
	}
	profile := in.Mock
	if !mock {
		if profile, err = a.oauthProfile(ctx, p, in.Code, state.Challenge); err != nil {
			return "", err
		}
		if profile.Name == "" {
			profile.Name = in.Name
		}
	}
	u, err := a.oauthUser(ctx, provider, profile)
	if err != nil {
		return "", err
	}
	return a.signClaims(Claims{Type: typeOAuthCode, Challenge: state.Challenge}, u.ID, oauthCodeTTL)
}

// oauthProfile menukar code dengan id_token. Token diterima langsung dari server provider lewat TLS, jadi menurut
// OpenID Connect Core 3.1.3.7 tanda tangannya tidak perlu diperiksa lagi; penerbit, tujuan, masa berlaku, dan nonce tetap diperiksa.
func (a *Auth) oauthProfile(ctx context.Context, p *oauthProvider, code, nonce string) (OAuthProfile, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {a.oauthCallback(p.name)},
		"client_id": {p.client.ID}, "client_secret": {p.client.Secret}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return OAuthProfile{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := syncClient.Do(req)
	if err != nil {
		return OAuthProfile{}, fmt.Errorf("%w: %w", ErrOAuthFailed, err)
	}
	defer res.Body.Close()
	var out struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || res.StatusCode != http.StatusOK {
		return OAuthProfile{}, fmt.Errorf("%w: %s membalas %s %s", ErrOAuthFailed, p.name, res.Status, out.Error)
	}
	var cl struct {
		Email    string `json:"email"`
		Verified any    `json:"email_verified"` // Apple bisa mengirim teks "true".
		Name     string `json:"name"`
		Nonce    string `json:"nonce"`
		jwt.RegisteredClaims
	}
	if _, _, err := jwt.NewParser().ParseUnverified(out.IDToken, &cl); err != nil {
		return OAuthProfile{}, fmt.Errorf("%w: %w", ErrOAuthFailed, err)
	}
	check := jwt.NewValidator(jwt.WithIssuer(p.issuer), jwt.WithAudience(p.client.ID), jwt.WithExpirationRequired(), jwt.WithLeeway(time.Minute))
	if err := check.Validate(cl); err != nil || cl.Nonce != nonce || cl.Subject == "" {
		return OAuthProfile{}, fmt.Errorf("%w: id_token %s tidak sesuai: %v", ErrOAuthFailed, p.name, err)
	}
	return OAuthProfile{cl.Subject, cl.Email, cl.Name, cl.Verified == true || cl.Verified == "true"}, nil
}

// oauthUser mencari akun yang cocok, atau membuat customer baru yang profilnya belum lengkap.
func (a *Auth) oauthUser(ctx context.Context, provider string, p OAuthProfile) (models.User, error) {
	u, err := a.users.ByOAuth(ctx, provider, p.Subject)
	if errors.Is(err, repository.ErrNotFound) {
		email, ok := models.NormalizeEmail(p.Email)
		if !ok || !p.EmailVerified {
			return u, ErrOAuthFailed
		}
		u, err = a.users.ByLogin(ctx, email)
		if errors.Is(err, repository.ErrNotFound) {
			name := strings.TrimSpace(p.Name)
			if n := len([]rune(name)); n < 2 || n > 100 {
				name, _, _ = strings.Cut(email, "@")
			}
			u, err = a.users.CreateOAuth(ctx, name, email, provider, p.Subject)
			if errors.Is(err, repository.ErrEmailTaken) {
				err = ErrOAuthTaken
			}
			return u, err
		}
		if err != nil {
			return u, err
		}
		// Akun yang email-nya belum dikonfirmasi bisa saja didaftarkan orang lain dengan password buatannya.
		if !u.IsVerified || models.IsAdmin(u.Role) {
			return u, ErrOAuthTaken
		}
		if err := a.users.LinkOAuth(ctx, u.ID, provider, p.Subject); err != nil {
			return u, err
		}
	}
	switch {
	case err != nil:
		return u, err
	case models.IsAdmin(u.Role): // Admin hanya masuk lewat /admin/login.
		return u, ErrOAuthTaken
	case !u.IsActive:
		return u, ErrInactive
	}
	return u, nil
}

// OAuthExchange menukar kode dari callback dengan sesi. Kode hanya berlaku sekali.
func (a *Auth) OAuthExchange(ctx context.Context, code, verifier string) (Session, error) {
	cl, err := a.parse(code, typeOAuthCode)
	if err != nil || cl.Challenge != hashToken(verifier) {
		return Session{}, ErrInvalidToken
	}
	fresh, err := a.users.ConsumeToken(ctx, hashToken(code), cl.ExpiresAt.Time)
	if err != nil {
		return Session{}, err
	}
	if !fresh {
		return Session{}, ErrInvalidToken
	}
	u, err := a.users.ByID(ctx, cl.Subject)
	if errors.Is(err, repository.ErrNotFound) || (err == nil && !u.IsActive) {
		return Session{}, ErrInvalidToken
	}
	if err != nil {
		return Session{}, err
	}
	return a.session(ctx, u)
}

// CompleteProfile mengisi username, telepon, dan lokasi akun OAuth baru.
func (a *Auth) CompleteProfile(ctx context.Context, id string, in models.ProfileCompletion) (Session, error) {
	if errs := in.Normalize(); len(errs) > 0 {
		return Session{}, InvalidError(errs)
	}
	u, err := a.users.CompleteProfile(ctx, id, in)
	if errors.Is(err, repository.ErrNotFound) {
		return Session{}, ErrProfileCompleted
	}
	if err != nil {
		return Session{}, err
	}
	return a.session(ctx, u)
}

// signClaims menandatangani token jangka pendek yang bukan sesi.
func (a *Auth) signClaims(cl Claims, subject string, ttl time.Duration) (string, error) {
	now := time.Now()
	cl.RegisteredClaims = jwt.RegisteredClaims{ID: rand.Text(), Subject: subject, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl))}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, cl).SignedString([]byte(a.cfg.JWTSecret))
}
