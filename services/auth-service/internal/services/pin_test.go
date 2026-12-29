package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/models"
)

func (m *storeMock) PINHash(_ context.Context, id string) (string, error) {
	a := m.Called(id)
	return a.String(0), a.Error(1)
}

func (m *storeMock) SetPIN(_ context.Context, id, hash string) error {
	return m.Called(id, hash).Error(0)
}

func TestPINMudahDitebak(t *testing.T) {
	for _, pin := range []string{"000000", "123456", "654321", "789012", "121212", "123123", "112233", "12345", "abcdef"} {
		assert.True(t, weakPIN(pin), pin)
	}
	for _, pin := range []string{"402913", "918273", "100200"} {
		assert.False(t, weakPIN(pin), pin)
	}
}

func TestPINTerkunciSetelahLimaSalah(t *testing.T) {
	u := user("ada", models.RoleCustomer, true)
	a, codes, _, _ := withCodes(t, u)
	codes.On("PINHash", "ada").Return(hashOf(t, "402913"), nil)

	token, _, err := a.VerifyPIN(t.Context(), "ada", "402913")
	require.NoError(t, err)
	_, err = a.parse(token, typePIN)
	assert.NoError(t, err)
	assert.Error(t, access(a, token), "token PIN bukan access token")

	for range maxPINFailures {
		_, _, err = a.VerifyPIN(t.Context(), "ada", "918273")
		assert.ErrorIs(t, err, ErrPINWrong)
	}
	_, _, err = a.VerifyPIN(t.Context(), "ada", "402913")
	assert.ErrorIs(t, err, ErrPINLocked)
}

func TestPINDibuatDenganKodeEmail(t *testing.T) {
	u := user("ada", models.RoleCustomer, true)
	a, codes, mail, box := withCodes(t, u)
	ch, err := a.RequestPINCode(t.Context(), "ada")
	require.NoError(t, err)
	code := receive(t, box)
	assert.ErrorIs(t, a.SetPIN(t.Context(), "ada", ch.ID, code, "123456"), ErrPINWeak)
	_, err = a.VerifyCode(t.Context(), ch.ID, code)
	assert.ErrorIs(t, err, ErrOTPInvalid, "kode PIN tidak bisa dipakai masuk")

	done := make(chan struct{})
	codes.On("SetPIN", "ada", mock.Anything).Return(nil)
	mail.On("SendNotification", u.Email, "ada", mock.Anything, mock.Anything).Run(func(mock.Arguments) { close(done) }).Return(nil)
	require.NoError(t, a.SetPIN(t.Context(), "ada", ch.ID, code, "402913"))
	<-done
}
