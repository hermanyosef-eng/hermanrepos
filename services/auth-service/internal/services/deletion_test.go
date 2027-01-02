package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/storage"
)

// deletedStore mencatat penghapusan. Seperti repository, perubahan hanya tersimpan bila sync berhasil.
type deletedStore struct {
	Store
	user   models.User
	hash   string
	avatar *string
}

func (s *deletedStore) ByID(context.Context, string) (models.User, error)          { return s.user, nil }
func (s *deletedStore) TokenRevoked(context.Context, string) (bool, error)         { return false, nil }
func (s *deletedStore) DeleteAccount(_ context.Context, id, hash string, sync func() error) (*string, error) {
	if err := sync(); err != nil {
		return nil, err
	}
	s.hash = hash
	s.user.FullName, s.user.Email, s.user.PasswordHash, s.user.IsActive = models.DeletedName, models.DeletedEmail(id), hash, false
	return s.avatar, nil
}

func (s *deletedStore) PublicFiles(context.Context, string) ([]string, error) { return nil, nil }

func TestDeleteAccount(t *testing.T) {
	obligations, down, synced := `{"active_bookings":0,"open_payouts":0}`, false, 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/status") {
			synced++
		}
		_, _ = w.Write([]byte(`{"data":` + obligations + `}`))
	}))
	defer upstream.Close()

	setup := func(t *testing.T, hash string) (*Auth, *deletedStore, string) {
		t.Helper()
		a, _, _ := newAuth(t, config.Config{SpaceServiceURL: upstream.URL, BookingServiceURL: upstream.URL, InboxServiceURL: upstream.URL})
		s := &deletedStore{user: user("u1", models.RoleCustomer, true)}
		s.user.PasswordHash = hash
		a.users = s
		session, err := a.session(t.Context(), s.user)
		require.NoError(t, err)
		obligations, down, synced = `{"active_bookings":0,"open_payouts":0}`, false, 0
		return a, s, session.AccessToken
	}
	hash := hashOf(t, password)

	t.Run("berhasil menganonimkan dan mencabut sesi", func(t *testing.T) {
		a, s, token := setup(t, hash)
		files, err := storage.NewLocal(t.TempDir())
		require.NoError(t, err)
		for _, name := range []string{"u1_ktp.jpg", "u2_ktp.jpg"} {
			require.NoError(t, files.Put(t.Context(), name, strings.NewReader("x"), 1, "image/jpeg"))
		}
		a.UseKYCFiles(files)
		require.NoError(t, access(a, token))
		require.NoError(t, a.DeleteAccount(t.Context(), "u1", token, password))
		assert.Equal(t, "Deleted User", s.user.FullName)
		assert.Equal(t, "deleted_u1@invalid.local", s.user.Email)
		assert.True(t, s.user.IsDeleted())
		assert.Error(t, bcrypt.CompareHashAndPassword([]byte(s.hash), []byte(password)), "password lama tidak berlaku lagi")
		assert.ErrorIs(t, access(a, token), ErrInvalidToken)
		assert.Equal(t, 2, synced, "space-service dan booking-service diberi tahu")
		left, err := files.List(t.Context(), "")
		require.NoError(t, err)
		require.Len(t, left, 1, "hanya foto identitas miliknya yang terhapus")
		assert.Equal(t, "u2_ktp.jpg", left[0].Name)
	})
	for name, tc := range map[string]struct {
		password, obligations string
		down                  bool
		want                  error
	}{
		"password salah":               {"salah", `{}`, false, ErrWrongPassword},
		"masih ada booking aktif":      {password, `{"active_bookings":1}`, false, ErrActiveBookings},
		"masih ada payout":             {password, `{"open_payouts":1}`, false, ErrOpenPayout},
		"jawaban kosong":               {password, `null`, false, ErrSync},
		"booking-service tidak hidup": {password, `{}`, true, ErrSync},
	} {
		t.Run(name, func(t *testing.T) {
			a, s, token := setup(t, hash)
			obligations, down = tc.obligations, tc.down
			assert.ErrorIs(t, a.DeleteAccount(t.Context(), "u1", token, tc.password), tc.want)
			assert.Empty(t, s.hash, "akun tidak berubah")
			assert.Zero(t, synced)
		})
	}
	t.Run("password tidak bisa ditebak terus", func(t *testing.T) {
		a, _, token := setup(t, hash)
		for range maxLoginFailures {
			assert.ErrorIs(t, a.DeleteAccount(t.Context(), "u1", token, "salah"), ErrWrongPassword)
		}
		assert.ErrorIs(t, a.DeleteAccount(t.Context(), "u1", token, password), ErrThrottled)
	})
	t.Run("admin ditolak", func(t *testing.T) {
		a, s, token := setup(t, hash)
		s.user.Role = models.RoleSuperadmin
		assert.ErrorIs(t, a.DeleteAccount(t.Context(), "u1", token, password), ErrNotAllowed)
	})
	t.Run("akun Google harus baru login", func(t *testing.T) {
		a, s, token := setup(t, "")
		old, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{Type: typeAccess, RegisteredClaims: jwt.RegisteredClaims{Subject: "u1",
			IssuedAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}).SignedString([]byte(a.cfg.JWTSecret))
		require.NoError(t, err)
		assert.ErrorIs(t, a.DeleteAccount(t.Context(), "u1", old, ""), ErrReauth)
		assert.Empty(t, s.hash)
		assert.NoError(t, a.DeleteAccount(t.Context(), "u1", token, ""))
	})
}

func TestKonfirmasiHapusAkun(t *testing.T) {
	for word, want := range map[string]bool{"HAPUS": true, " DELETE ": true, "hapus": false, "": false, "YA": false} {
		assert.Equal(t, want, models.DeletionInput{Confirm: word}.Confirmed(), word)
	}
}
