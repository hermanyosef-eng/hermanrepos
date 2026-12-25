package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

func (m *storeMock) ByOAuth(_ context.Context, provider, subject string) (models.User, error) {
	a := m.Called(provider, subject)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) CreateOAuth(_ context.Context, name, email, provider, subject string) (models.User, error) {
	a := m.Called(name, email, provider, subject)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) LinkOAuth(_ context.Context, id, provider, subject string) error {
	return m.Called(id, provider, subject).Error(0)
}

func (m *storeMock) ConsumeToken(_ context.Context, hash string, _ time.Time) (bool, error) {
	fresh := !m.revoked[hash]
	m.revoked[hash] = true
	return fresh, nil
}

const verifier = "rahasia-acak-milik-browser"

var devConfig = config.Config{Env: "development", PublicAPIURL: "http://api.test/api/v1"}

// startOAuth memulai login dan mengembalikan state yang ikut ke provider.
func startOAuth(t *testing.T, a *Auth, provider string) string {
	t.Helper()
	target, err := a.OAuthStart(provider, hashToken(verifier))
	require.NoError(t, err)
	u, err := url.Parse(target)
	require.NoError(t, err)
	return u.Query().Get("state")
}

func TestOAuthUserBaruHarusMelengkapiProfil(t *testing.T) {
	a, store, _ := newAuth(t, devConfig)
	fresh := user("u1", models.RoleCustomer, true)
	store.On("ByOAuth", "google", "mock:raka@test.local").Return(models.User{}, repository.ErrNotFound)
	store.On("ByLogin", "raka@test.local").Return(models.User{}, repository.ErrNotFound)
	store.On("CreateOAuth", "Raka", "raka@test.local", "google", "mock:raka@test.local").Return(fresh, nil)
	store.On("ByID", "u1").Return(fresh, nil)

	profile := OAuthProfile{Subject: "mock:raka@test.local", Email: "raka@test.local", Name: "Raka", EmailVerified: true}
	code, err := a.OAuthFinish(t.Context(), "google", OAuthCallback{State: startOAuth(t, a, "google"), Mock: profile})
	require.NoError(t, err)

	_, err = a.OAuthExchange(t.Context(), code, "browser-lain")
	assert.ErrorIs(t, err, ErrInvalidToken, "kode milik browser lain")
	_, err = a.CheckAccess(t.Context(), code)
	assert.ErrorIs(t, err, ErrInvalidToken, "kode bukan access token")
	s, err := a.OAuthExchange(t.Context(), code, verifier)
	require.NoError(t, err)
	assert.False(t, s.User.ProfileCompleted)
	_, err = a.OAuthExchange(t.Context(), code, verifier)
	assert.ErrorIs(t, err, ErrInvalidToken, "kode hanya sekali pakai")
}

func TestOAuthAkunYangSudahAda(t *testing.T) {
	profile := OAuthProfile{Subject: "s1", Email: "u1@test.local", Name: "Raka", EmailVerified: true}
	verified := user("u1", models.RoleCustomer, true)
	verified.IsVerified = true
	admin, off := verified, verified
	admin.Role, off.IsActive = models.RoleCoAdmin, false
	for name, tc := range map[string]struct {
		existing models.User
		profile  OAuthProfile
		link     bool
		want     error
	}{
		"email terverifikasi dihubungkan": {verified, profile, true, nil},
		// Bisa saja didaftarkan orang lain yang masih tahu password-nya.
		"email akun belum dikonfirmasi": {user("u1", models.RoleCustomer, true), profile, false, ErrOAuthTaken},
		"akun admin":                    {admin, profile, false, ErrOAuthTaken},
		"akun nonaktif":                 {off, profile, true, ErrInactive},
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, devConfig)
			store.On("ByOAuth", "apple", "s1").Return(models.User{}, repository.ErrNotFound)
			store.On("ByLogin", "u1@test.local").Return(tc.existing, nil)
			if tc.link {
				store.On("LinkOAuth", "u1", "apple", "s1").Return(nil)
			}
			_, err := a.OAuthFinish(t.Context(), "apple", OAuthCallback{State: startOAuth(t, a, "apple"), Mock: tc.profile})
			assert.ErrorIs(t, err, tc.want)
		})
	}
	t.Run("email belum dibuktikan provider", func(t *testing.T) {
		a, store, _ := newAuth(t, devConfig)
		store.On("ByOAuth", "apple", "s1").Return(models.User{}, repository.ErrNotFound)
		unproven := profile
		unproven.EmailVerified = false
		_, err := a.OAuthFinish(t.Context(), "apple", OAuthCallback{State: startOAuth(t, a, "apple"), Mock: unproven})
		assert.ErrorIs(t, err, ErrOAuthFailed)
	})
}

func TestOAuthStateDanKonfigurasi(t *testing.T) {
	a, _, _ := newAuth(t, devConfig)
	_, err := a.OAuthFinish(t.Context(), "google", OAuthCallback{State: "palsu"})
	assert.ErrorIs(t, err, ErrOAuthFailed)
	_, err = a.OAuthFinish(t.Context(), "google", OAuthCallback{State: startOAuth(t, a, "apple")})
	assert.ErrorIs(t, err, ErrOAuthFailed, "state milik provider lain")
	_, err = a.OAuthStart("google", "bukan-hash")
	assert.ErrorIs(t, err, ErrOAuthFailed)
	_, err = a.OAuthStart("facebook", hashToken(verifier))
	assert.ErrorIs(t, err, ErrOAuthUnavailable)

	production, _, _ := newAuth(t, config.Config{Env: "production"})
	_, err = production.OAuthStart("google", hashToken(verifier))
	assert.ErrorIs(t, err, ErrOAuthUnavailable, "simulasi hanya ada di development")
	assert.False(t, production.OAuthMock("google"))

	real, _, _ := newAuth(t, config.Config{Env: "production", PublicAPIURL: "https://api.test/api/v1", Apple: config.OAuthClient{ID: "id", Secret: "rahasia"}})
	target, err := real.OAuthStart("apple", hashToken(verifier))
	require.NoError(t, err)
	u, _ := url.Parse(target)
	assert.Equal(t, "appleid.apple.com", u.Host)
	assert.Equal(t, "https://api.test/api/v1/auth/oauth/apple/callback", u.Query().Get("redirect_uri"))
	assert.Equal(t, "form_post", u.Query().Get("response_mode"))
	assert.NotContains(t, target, "rahasia")
}

func TestOAuthMemeriksaIDToken(t *testing.T) {
	nonce := hashToken(verifier)
	valid := jwt.MapClaims{"iss": "https://accounts.google.com", "aud": "id", "sub": "g1", "exp": time.Now().Add(time.Hour).Unix(),
		"email": "raka@test.local", "email_verified": true, "name": "Raka", "nonce": nonce}
	for name, tc := range map[string]struct {
		key   string
		value any
		ok    bool
	}{
		"sah":                  {"name", "Raka", true},
		"email_verified teks":  {"email_verified", "true", true},
		"penerbit lain":        {"iss", "https://jahat.test", false},
		"untuk aplikasi lain":  {"aud", "lain", false},
		"kedaluwarsa":          {"exp", time.Now().Add(-time.Hour).Unix(), false},
		"nonce milik login lain": {"nonce", "x", false},
		"tanpa subject":        {"sub", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			claims := jwt.MapClaims{}
			for k, v := range valid {
				claims[k] = v
			}
			claims[tc.key] = tc.value
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("kunci-provider"))
			require.NoError(t, err)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "kode", r.FormValue("code"))
				assert.Equal(t, "rahasia", r.FormValue("client_secret"))
				_ = json.NewEncoder(w).Encode(map[string]string{"id_token": token})
			}))
			defer srv.Close()

			cfg := devConfig
			cfg.Google = config.OAuthClient{ID: "id", Secret: "rahasia"}
			a, _, _ := newAuth(t, cfg)
			p := *a.oauth["google"]
			p.tokenURL = srv.URL
			got, err := a.oauthProfile(t.Context(), &p, "kode", nonce)
			if !tc.ok {
				assert.ErrorIs(t, err, ErrOAuthFailed)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, OAuthProfile{"g1", "raka@test.local", "Raka", true}, got)
		})
	}
}
