package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

func (m *storeMock) CreatePasswordReset(_ context.Context, id, email, hash string, expires time.Time) error {
	return m.Called(id, email, hash, expires).Error(0)
}

func (m *mailMock) SendNotification(to, name, subject, body string) error {
	return m.Called(to, name, subject, body).Error(0)
}

func TestSendReset(t *testing.T) {
	t.Run("token hanya ada di email", func(t *testing.T) {
		a, store, mail := newAuth(t, config.Config{PublicAppURL: "http://app"})
		store.On("ByLogin", "ada@test.local").Return(user("ada", models.RoleCustomer, true), nil)
		var stored string
		store.On("CreatePasswordReset", "ada", "ada@test.local", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			stored = args.String(2)
			assert.WithinDuration(t, time.Now().Add(time.Hour), args.Get(3).(time.Time), time.Minute)
		}).Return(nil)
		mail.On("SendNotification", "ada@test.local", "ada", mock.Anything, mock.Anything).Return(nil)
		require.NoError(t, a.sendReset(t.Context(), "ada@test.local", false))
		body := mail.Calls[0].Arguments.String(3)
		_, rest, ok := strings.Cut(body, "http://app/reset-password#")
		require.True(t, ok)
		token, _, _ := strings.Cut(rest, "\n")
		assert.Equal(t, hashToken(token), stored)
		assert.NotContains(t, body, stored)
	})
	// Mock tanpa CreatePasswordReset dan SendNotification membuktikan tidak ada link yang dibuat.
	for name, tc := range map[string]struct {
		login string
		user  models.User
		err   error
		admin bool
	}{
		"email tidak dikenal":            {"x@test.local", models.User{}, repository.ErrNotFound, false},
		"akun nonaktif":                  {"ada@test.local", user("ada", models.RoleCustomer, false), nil, false},
		"admin lewat halaman biasa":      {"adm@test.local", user("adm", models.RoleSuperadmin, true), nil, false},
		"customer lewat halaman admin":   {"ada@test.local", user("ada", models.RoleCustomer, true), nil, true},
		"username, bukan alamat email":   {"ada", user("ada", models.RoleCustomer, true), nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			store.On("ByLogin", tc.login).Return(tc.user, tc.err)
			assert.NoError(t, a.sendReset(t.Context(), tc.login, tc.admin))
		})
	}
}

func TestLinkResetDibatasiPerEmail(t *testing.T) {
	a, _, _ := newAuth(t, config.Config{})
	for range maxResets {
		assert.False(t, a.resets.blocked("ada@test.local"))
		a.resets.add("ada@test.local")
	}
	assert.True(t, a.resets.blocked("ada@test.local"))
	assert.False(t, a.resets.blocked("lain@test.local"))
}
