package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
)

func (m *storeMock) HasSuperadmin(context.Context) (bool, error) {
	a := m.Called()
	return a.Bool(0), a.Error(1)
}

func (m *storeMock) RecoverSuperadmin(_ context.Context, email, hash string) (models.User, error) {
	a := m.Called(email, hash)
	return a.Get(0).(models.User), a.Error(1)
}

func (m *storeMock) TouchSession(_ context.Context, id, sid string) error { return m.Called(id, sid).Error(0) }

func TestSeedTidakMembuatSuperadminKedua(t *testing.T) {
	a, store, _ := newAuth(t, config.Config{AdminEmail: "baru@test.local", AdminPassword: password})
	store.On("HasSuperadmin").Return(true, nil)
	require.NoError(t, a.SeedAdmin(t.Context())) // tanpa SeedAccount di mock: memanggilnya akan panic
}

func TestPemulihanSuperadmin(t *testing.T) {
	a, store, mail := newAuth(t, config.Config{AdminEmail: "admin@test.local", AdminPassword: password, SuperadminReset: true})
	store.On("HasSuperadmin").Return(true, nil)
	u := user("a", models.RoleSuperadmin, true)
	store.On("RecoverSuperadmin", "admin@test.local", mock.Anything).Return(u, nil)
	done := make(chan struct{})
	mail.On("SendNotification", u.Email, "a", mock.Anything, mock.Anything).Run(func(mock.Arguments) { close(done) }).Return(nil)
	a.failures.add("a")
	require.NoError(t, a.SeedAdmin(t.Context()))
	assert.False(t, a.failures.blocked("a"))
	<-done
}

func TestSesiAdminIdle(t *testing.T) {
	for name, tc := range map[string]struct {
		role string
		idle time.Duration
		want error
	}{
		"admin masih aktif":        {models.RoleCoAdmin, 14 * time.Minute, nil},
		"admin idle":               {models.RoleSuperadmin, 16 * time.Minute, ErrSessionIdle},
		"customer tidak dibatasi": {models.RoleCustomer, 24 * time.Hour, nil},
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			u := user("a", tc.role, true)
			s, err := a.session(t.Context(), u)
			require.NoError(t, err)
			seen := time.Now().Add(-tc.idle)
			u.ActiveSession, u.SessionSeenAt = store.sessions["a"], &seen
			store.On("ByID", "a").Return(u, nil)
			assert.ErrorIs(t, access(a, s.AccessToken), tc.want)
			// Sesi yang sudah idle tidak bisa dihidupkan lagi.
			if tc.want != nil {
				assert.ErrorIs(t, a.Activity(t.Context(), s.AccessToken), ErrSessionIdle)
			} else if models.IsAdmin(tc.role) {
				store.On("TouchSession", "a", u.ActiveSession).Return(nil)
				assert.NoError(t, a.Activity(t.Context(), s.AccessToken))
			}
		})
	}
}
