package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
)

func TestLogoutMencabutTokenPerangkatIniSaja(t *testing.T) {
	a, store, _ := newAuth(t, config.Config{})
	u := user("u1", models.RoleCustomer, true)
	store.On("ByID", "u1").Return(u, nil)
	here, err := a.session(u)
	require.NoError(t, err)
	other, err := a.session(u)
	require.NoError(t, err)
	require.NotEqual(t, here.AccessToken, other.AccessToken, "dua login di detik yang sama tetap punya token berbeda")
	require.NoError(t, a.CheckAccess(t.Context(), here.AccessToken))

	require.NoError(t, a.Logout(t.Context(), here.AccessToken, here.RefreshToken))
	assert.ErrorIs(t, a.CheckAccess(t.Context(), here.AccessToken), ErrInvalidToken)
	_, err = a.Refresh(t.Context(), here.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidToken)
	assert.NoError(t, a.CheckAccess(t.Context(), other.AccessToken))

	require.NoError(t, a.Logout(t.Context(), "rusak", ""), "token yang tidak valid dilewati")
}
