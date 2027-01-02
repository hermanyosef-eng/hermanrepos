package services

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/storage"
)

// storeMock hanya mengisi method yang dipakai test. Method lain memanggil Store yang nil, jadi langsung panic.
type storeMock struct {
	mock.Mock
	Store
	revoked  map[string]bool
	sessions map[string]string
}

func (m *storeMock) RevokeToken(_ context.Context, hash string, _ time.Time) error {
	m.revoked[hash] = true
	return nil
}

func (m *storeMock) SetActiveSession(_ context.Context, id, sid string) error {
	m.sessions[id] = sid
	return nil
}

func (m *storeMock) TokenRevoked(_ context.Context, hash string) (bool, error) { return m.revoked[hash], nil }

func (m *storeMock) ByLogin(_ context.Context, login string) (models.User, error) {
	a := m.Called(login)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) ByID(_ context.Context, id string) (models.User, error) {
	a := m.Called(id)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) SetPassword(_ context.Context, id, hash string) error {
	return m.Called(id, hash).Error(0)
}

func (m *storeMock) Update(_ context.Context, id string, in models.AdminUserInput) (models.User, error) {
	a := m.Called(id, in)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) CreateInvitation(_ context.Context, email, by, hash string, exp time.Time) (models.Invitation, error) {
	a := m.Called(email, by, hash, exp)
	return a.Get(0).(models.Invitation), a.Error(1)
}

// SetActive meniru repository: perubahan hanya berlaku bila sync berhasil.
func (m *storeMock) SetActive(_ context.Context, id string, active bool, sync func() error) (models.User, error) {
	a := m.Called(id, active)
	return a.Get(0).(models.User), sync()
}

func (m *storeMock) AddCapabilities(_ context.Context, id string, _ []string, in models.SpaceownerInput) (models.User, error) {
	a := m.MethodCalled("BecomeSpaceowner", id, in)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) SetAvatar(_ context.Context, id string, url *string) (*string, error) {
	a := m.Called(id, url)
	return a.Get(0).(*string), a.Error(1)
}

type mailMock struct {
	mock.Mock
	Mailer
}

func (m *mailMock) SendInvitation(to, inviter, link string) error {
	return m.Called(to, inviter, link).Error(0)
}

const password = "rahasia-uji-123"

func hashOf(t *testing.T, s string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(s), bcrypt.MinCost)
	require.NoError(t, err)
	return string(h)
}

func newAuth(t *testing.T, cfg config.Config) (*Auth, *storeMock, *mailMock) {
	t.Helper()
	files, err := storage.NewLocal(cmp.Or(cfg.Media.Dir, t.TempDir()))
	require.NoError(t, err)
	cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL = "secret-khusus-unit-test-32-karakter", time.Hour, 24*time.Hour
	store, mail := &storeMock{revoked: map[string]bool{}, sessions: map[string]string{}}, &mailMock{}
	a, err := NewAuth(cfg, store, mail, files)
	require.NoError(t, err)
	t.Cleanup(func() { store.AssertExpectations(t); mail.AssertExpectations(t) })
	return a, store, mail
}

func user(id, role string, active bool) models.User {
	return models.User{ID: id, FullName: id, Email: id + "@test.local", Role: role, IsActive: active}
}

func access(a *Auth, token string) error {
	_, err := a.CheckAccess(context.Background(), token)
	return err
}

func TestLogin(t *testing.T) {
	hash := hashOf(t, password)
	for _, tc := range []struct {
		name, role, password string
		active, adminDoor    bool
		want                 error
	}{
		{"customer aktif", models.RoleCustomer, password, true, false, nil},
		{"superadmin lewat pintu admin", models.RoleSuperadmin, password, true, true, nil},
		{"password salah", models.RoleCustomer, "salah", true, false, ErrInvalidCredentials},
		{"nonaktif", models.RoleCustomer, password, false, false, ErrInactive},
		{"co_admin nonaktif", models.RoleCoAdmin, password, false, true, ErrInactive},
		// Status nonaktif tidak boleh bocor ke orang yang tidak tahu password-nya.
		{"nonaktif dan password salah", models.RoleCustomer, "salah", false, false, ErrInvalidCredentials},
		{"admin lewat pintu user", models.RoleSuperadmin, password, true, false, ErrInvalidCredentials},
		{"customer lewat pintu admin", models.RoleCustomer, password, true, true, ErrInvalidCredentials},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			u := user("u1", tc.role, tc.active)
			u.PasswordHash = hash
			store.On("ByLogin", "u1@test.local").Return(u, nil)

			s, err := a.Login(t.Context(), " U1@test.local ", tc.password, tc.adminDoor)
			assert.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.want == nil, s.AccessToken != "")
		})
	}
	t.Run("akun tidak ada", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		store.On("ByLogin", "x").Return(models.User{}, repository.ErrNotFound)
		_, err := a.Login(t.Context(), "x", password, false)
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})
}

func TestSesiCustomerTidakBisaDiperpanjang(t *testing.T) {
	a, _, _ := newAuth(t, config.Config{}) // AccessTTL 1 jam, RefreshTTL 24 jam
	u := user("u1", models.RoleCustomer, true)
	s, err := a.tokens(u, "", time.Now().Add(-59*time.Minute), false)
	require.NoError(t, err)
	assert.LessOrEqual(t, s.ExpiresIn, 60, "tinggal sisa sejak login")
	cl, err := a.parse(s.RefreshToken, typeRefresh)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(time.Minute), cl.ExpiresAt.Time, 5*time.Second)
	_, err = a.tokens(u, "", time.Now().Add(-2*time.Hour), false)
	assert.ErrorIs(t, err, ErrInvalidToken)

	a.cfg.RememberTTL = 30 * 24 * time.Hour
	s, err = a.session(WithRemember(t.Context(), true), u)
	require.NoError(t, err)
	assert.InDelta(t, (30 * 24 * time.Hour).Seconds(), s.ExpiresIn, 5, "Ingat saya")
	admin, err := a.tokens(user("a1", models.RoleSuperadmin, true), "sid", time.Now(), true)
	require.NoError(t, err)
	assert.Equal(t, 3600, admin.ExpiresIn, "admin tidak punya Ingat saya")
}

func TestCheckAccess(t *testing.T) {
	a, store, _ := newAuth(t, config.Config{})
	s, err := a.session(t.Context(), user("u1", models.RoleCustomer, true))
	require.NoError(t, err)

	changed := time.Now().Add(time.Minute)
	reset := user("u1", models.RoleCustomer, true)
	reset.PasswordChangedAt = &changed
	for name, tc := range map[string]struct {
		now  models.User
		want error
	}{
		"masih sama":       {user("u1", models.RoleCustomer, true), nil},
		"dinonaktifkan":    {user("u1", models.RoleCustomer, false), ErrInvalidToken},
		"role berubah":     {user("u1", models.RoleSpaceowner, true), ErrInvalidToken},
		"password diganti": {reset, ErrInvalidToken},
	} {
		t.Run(name, func(t *testing.T) {
			store.On("ByID", "u1").Return(tc.now, nil).Once()
			assert.ErrorIs(t, access(a, s.AccessToken), tc.want)
		})
	}
	assert.ErrorIs(t, access(a, s.RefreshToken), ErrInvalidToken, "refresh token bukan access token")
}

// statusServers meniru space-service dan booking-service.
func statusServers(t *testing.T, status int) (config.Config, *[]string) {
	t.Helper()
	calls := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls = append(*calls, r.Method+" "+r.URL.Path)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return config.Config{SpaceServiceURL: srv.URL + "/space", BookingServiceURL: srv.URL + "/booking", InboxServiceURL: srv.URL + "/inbox"}, calls
}

func TestSetUserStatus(t *testing.T) {
	for _, tc := range []struct {
		name          string
		actor, target models.User
		want          error
	}{
		{"superadmin ke co_admin", user("a", models.RoleSuperadmin, true), user("b", models.RoleCoAdmin, true), nil},
		{"superadmin ke superadmin lain", user("a", models.RoleSuperadmin, true), user("b", models.RoleSuperadmin, true), ErrSuperadmin},
		{"co_admin ke spaceowner", user("a", models.RoleCoAdmin, true), user("b", models.RoleSpaceowner, true), nil},
		{"co_admin ke superadmin", user("a", models.RoleCoAdmin, true), user("b", models.RoleSuperadmin, true), ErrNotAllowed},
		{"co_admin ke co_admin lain", user("a", models.RoleCoAdmin, true), user("b", models.RoleCoAdmin, true), ErrNotAllowed},
		{"superadmin yang sudah nonaktif", user("a", models.RoleSuperadmin, false), user("b", models.RoleCustomer, true), ErrNotAllowed},
		{"diri sendiri", user("a", models.RoleSuperadmin, true), user("a", models.RoleSuperadmin, true), ErrOwnAccount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, calls := statusServers(t, http.StatusOK)
			a, store, _ := newAuth(t, cfg)
			store.On("ByID", tc.actor.ID).Return(tc.actor, nil)
			if tc.target.ID != tc.actor.ID {
				store.On("ByID", tc.target.ID).Return(tc.target, nil)
			}
			if tc.want == nil {
				store.On("SetActive", tc.target.ID, false).Return(tc.target, nil)
			}
			_, err := a.SetUserStatus(t.Context(), tc.actor.ID, tc.target.ID, false)
			assert.ErrorIs(t, err, tc.want)
			if tc.want == nil {
				assert.Equal(t, []string{"PUT /space/internal/users/b/status", "PUT /booking/internal/users/b/status"}, *calls)
			} else {
				assert.Empty(t, *calls, "service lain tidak boleh dikabari")
			}
		})
	}
	t.Run("service lain gagal", func(t *testing.T) {
		cfg, _ := statusServers(t, http.StatusInternalServerError)
		a, store, _ := newAuth(t, cfg)
		store.On("ByID", "a").Return(user("a", models.RoleSuperadmin, true), nil)
		store.On("ByID", "b").Return(user("b", models.RoleSpaceowner, true), nil)
		store.On("SetActive", "b", false).Return(models.User{}, nil)
		_, err := a.SetUserStatus(t.Context(), "a", "b", false)
		assert.ErrorIs(t, err, ErrSync)
	})
}

func TestAdminUpdateUser(t *testing.T) {
	named := func(id, name string) models.User {
		u := user(id, models.RoleSuperadmin, true)
		u.Username = &name
		return u
	}
	username := func(s string) models.AdminUserInput { return models.AdminUserInput{Username: &s} }
	role := func(r string) models.AdminUserInput { return models.AdminUserInput{Role: &r} }
	for _, tc := range []struct {
		name      string
		actorRole string
		target    models.User
		in        models.AdminUserInput
		want      error
	}{
		{"co_admin mengedit superadmin", models.RoleCoAdmin, user("b", models.RoleSuperadmin, true), models.AdminUserInput{}, ErrNotAllowed},
		{"superadmin mengedit co_admin", models.RoleSuperadmin, user("b", models.RoleCoAdmin, true), models.AdminUserInput{}, nil},
		{"customer menjadi spaceowner", models.RoleCoAdmin, user("b", models.RoleCustomer, true), role(models.RoleSpaceowner), nil},
		{"customer menjadi admin tanpa undangan", models.RoleSuperadmin, user("b", models.RoleCustomer, true), role(models.RoleCoAdmin), ErrInviteOnly},
		{"mengganti role superadmin lain", models.RoleSuperadmin, user("b", models.RoleSuperadmin, true), role(models.RoleCustomer), ErrSuperadmin},
		{"menurunkan superadmin menjadi co_admin", models.RoleSuperadmin, user("b", models.RoleSuperadmin, true), role(models.RoleCoAdmin), ErrSuperadmin},
		{"co_admin menjadi superadmin", models.RoleSuperadmin, user("b", models.RoleCoAdmin, true), role(models.RoleSuperadmin), ErrInviteOnly},
		{"mengganti username superadmin", models.RoleSuperadmin, named("b", "penjaga"), username("lain"), ErrUsernameFixed},
		{"mengosongkan username superadmin", models.RoleSuperadmin, named("b", "penjaga"), username(""), ErrUsernameFixed},
		{"username superadmin dikirim tanpa berubah", models.RoleSuperadmin, named("b", "penjaga"), username("penjaga"), nil},
		{"mengisi username superadmin yang masih kosong", models.RoleSuperadmin, user("b", models.RoleSuperadmin, true), username("penjaga"), nil},
		{"mengganti role sendiri", models.RoleSuperadmin, user("a", models.RoleSuperadmin, true), role(models.RoleCustomer), ErrOwnAccount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			store.On("ByID", "a").Return(user("a", tc.actorRole, true), nil)
			if tc.target.ID != "a" {
				store.On("ByID", tc.target.ID).Return(tc.target, nil)
			}
			if tc.want == nil {
				store.On("Update", tc.target.ID, tc.in).Return(tc.target, nil)
			}
			_, _, err := a.AdminUpdateUser(t.Context(), "a", tc.target.ID, tc.in)
			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestInviteAdmin(t *testing.T) {
	t.Run("token hanya ada di email", func(t *testing.T) {
		a, store, mail := newAuth(t, config.Config{PublicAppURL: "http://app"})
		store.On("ByID", "a").Return(user("a", models.RoleSuperadmin, true), nil)
		store.On("ByLogin", "baru@test.local").Return(models.User{}, repository.ErrNotFound)
		var stored string
		store.On("CreateInvitation", "baru@test.local", "a", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) { stored = args.String(2) }).Return(models.Invitation{}, nil)
		mail.On("SendInvitation", "baru@test.local", "a", mock.Anything).Return(nil)

		_, err := a.InviteAdmin(t.Context(), "a", "baru@test.local")
		require.NoError(t, err)
		link := mail.Calls[0].Arguments.String(2)
		token := link[len("http://app/admin/invite#"):]
		assert.NotContains(t, link, stored)
		assert.Equal(t, hashToken(token), stored)
	})
	t.Run("email sudah punya akun", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		store.On("ByID", "a").Return(user("a", models.RoleSuperadmin, true), nil)
		store.On("ByLogin", "ada@test.local").Return(user("b", models.RoleCustomer, true), nil)
		_, err := a.InviteAdmin(t.Context(), "a", "ada@test.local")
		assert.ErrorIs(t, err, repository.ErrEmailTaken)
	})
	for _, role := range []string{models.RoleSpaceowner, models.RoleCoAdmin} {
		t.Run("ditolak untuk "+role, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			store.On("ByID", "a").Return(user("a", role, true), nil)
			_, err := a.InviteAdmin(t.Context(), "a", "baru@test.local")
			assert.ErrorIs(t, err, ErrNotAllowed)
		})
	}
}

func TestChangePassword(t *testing.T) {
	u := user("u1", models.RoleCustomer, true)
	u.PasswordHash = hashOf(t, password)

	t.Run("berhasil dan disimpan sebagai bcrypt", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		store.On("ByID", "u1").Return(u, nil)
		var stored string
		store.On("SetPassword", "u1", mock.Anything).Run(func(args mock.Arguments) { stored = args.String(1) }).Return(nil)
		s, err := a.ChangePassword(t.Context(), "u1", password, "password-baru-456")
		require.NoError(t, err)
		assert.NotEmpty(t, s.AccessToken)
		assert.NotContains(t, stored, "password-baru-456")
		assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(stored), []byte("password-baru-456")))
		assert.Error(t, bcrypt.CompareHashAndPassword([]byte(stored), []byte(password)))
	})
	for name, tc := range map[string]struct {
		current, next string
		want          error
	}{
		"current_password salah":  {"salah", "password-baru-456", ErrWrongPassword},
		"password baru sama saja": {password, password, ErrSamePassword},
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			store.On("ByID", "u1").Return(u, nil)
			_, err := a.ChangePassword(t.Context(), "u1", tc.current, tc.next)
			assert.ErrorIs(t, err, tc.want)
			store.AssertNotCalled(t, "SetPassword", mock.Anything, mock.Anything)
		})
	}
	t.Run("database gagal", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		down := errors.New("db mati")
		store.On("ByID", "u1").Return(u, nil)
		store.On("SetPassword", "u1", mock.Anything).Return(down)
		s, err := a.ChangePassword(t.Context(), "u1", password, "password-baru-456")
		assert.ErrorIs(t, err, down)
		assert.Empty(t, s.AccessToken)
	})
}

func TestAdminSatuPerangkat(t *testing.T) {
	for _, tc := range []struct {
		role string
		lama error
	}{{models.RoleSuperadmin, ErrSessionReplaced}, {models.RoleCoAdmin, ErrSessionReplaced}, {models.RoleCustomer, nil}, {models.RoleSpaceowner, nil}} {
		t.Run(tc.role, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			u := user("a", tc.role, true)
			u.IsSpaceowner = tc.role == models.RoleSpaceowner
			first, err := a.session(t.Context(), u)
			require.NoError(t, err)
			second, err := a.session(t.Context(), u)
			require.NoError(t, err)
			u.ActiveSession = store.sessions["a"]
			store.On("ByID", "a").Return(u, nil)

			assert.ErrorIs(t, access(a, first.AccessToken), tc.lama)
			_, err = a.Refresh(t.Context(), first.RefreshToken)
			assert.ErrorIs(t, err, tc.lama)
			assert.NoError(t, access(a, second.AccessToken))
			// Refresh meneruskan sesi yang sama, jadi token sebelumnya tidak ikut mati.
			renewed, err := a.Refresh(t.Context(), second.RefreshToken)
			require.NoError(t, err)
			assert.NoError(t, access(a, renewed.AccessToken))
			assert.NoError(t, access(a, second.AccessToken))
		})
	}
}
