package services

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

func (m *mailMock) SendNotification(to, name, subject, body string) error {
	return m.Called(to, name, subject, body).Error(0)
}

// codeStore meniru tabel auth_codes.
type codeStore struct {
	*storeMock
	codes map[string]*models.AuthCode
	used  map[string]bool
}

func (s codeStore) CreateCode(_ context.Context, c models.AuthCode) (string, error) {
	c.ID, c.CreatedAt = fakeID(), time.Now()
	s.codes[c.ID] = &c
	return c.ID, nil
}

func (s codeStore) LatestCode(_ context.Context, userID, purpose string) (models.AuthCode, error) {
	for _, c := range s.codes {
		if c.UserID == userID && c.Purpose == purpose && !s.used[c.ID] {
			return *c, nil
		}
	}
	return models.AuthCode{}, repository.ErrNotFound
}

func (s codeStore) AttemptCode(_ context.Context, id string) (models.AuthCode, error) {
	c, ok := s.codes[id]
	if !ok || s.used[id] {
		return models.AuthCode{}, repository.ErrNotFound
	}
	c.Attempts++
	return *c, nil
}

func (s codeStore) ConsumeCode(_ context.Context, id string) (bool, error) {
	fresh := !s.used[id]
	s.used[id] = true
	return fresh, nil
}

// outbox menangkap kode yang dikirim.
type outbox struct {
	sent  chan string
	phone string
}

func (o outbox) PhoneChannel() string { return o.phone }
func (o outbox) SendEmail(_ context.Context, to, _, code string) error {
	o.sent <- to + " " + code
	return nil
}
func (o outbox) SendPhone(_ context.Context, phone, code string) error {
	o.sent <- phone + " " + code
	return nil
}

var codeDigits = regexp.MustCompile(`\d{6}$`)

func withCodes(t *testing.T, u models.User) (*Auth, codeStore, *mailMock, outbox) {
	t.Helper()
	a, store, mail := newAuth(t, config.Config{})
	codes := codeStore{store, map[string]*models.AuthCode{}, map[string]bool{}}
	a.users = codes
	box := outbox{make(chan string, 10), "whatsapp"}
	a.UseOTP(box, true)
	store.On("ByLogin", u.Email).Return(u, nil).Maybe()
	store.On("ByID", u.ID).Return(u, nil).Maybe()
	return a, codes, mail, box
}

func receive(t *testing.T, box outbox) string {
	t.Helper()
	select {
	case msg := <-box.sent:
		return codeDigits.FindString(msg)
	case <-time.After(time.Second):
		t.Fatal("kode tidak dikirim")
		return ""
	}
}

func otherCode(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestMasukDenganKode(t *testing.T) {
	u := user("ada", models.RoleCustomer, true)
	u.IsVerified = true
	a, _, _, box := withCodes(t, u)
	ch, err := a.RequestCode(t.Context(), u.Email, models.ChannelEmail, PurposeLogin, false)
	require.NoError(t, err)
	code := receive(t, box)

	again, err := a.RequestCode(t.Context(), u.Email, models.ChannelEmail, PurposeLogin, false)
	require.NoError(t, err)
	assert.Equal(t, ch.ID, again.ID, "kode yang baru dikirim tidak digandakan")

	_, err = a.VerifyCode(t.Context(), ch.ID, otherCode(code))
	assert.ErrorIs(t, err, ErrOTPInvalid)
	s, err := a.VerifyCode(t.Context(), ch.ID, code)
	require.NoError(t, err)
	assert.Equal(t, u.ID, s.User.ID)
	_, err = a.VerifyCode(t.Context(), ch.ID, code)
	assert.ErrorIs(t, err, ErrOTPInvalid, "kode hanya sekali pakai")
}

func TestKodeTerkunciSetelahLimaTebakan(t *testing.T) {
	u := user("ada", models.RoleCustomer, true)
	u.IsVerified = true
	a, _, _, box := withCodes(t, u)
	ch, err := a.RequestCode(t.Context(), u.Email, models.ChannelEmail, PurposeLogin, false)
	require.NoError(t, err)
	code := receive(t, box)
	for range otpMaxAttempts {
		_, err = a.VerifyCode(t.Context(), ch.ID, otherCode(code))
		assert.ErrorIs(t, err, ErrOTPInvalid)
	}
	_, err = a.VerifyCode(t.Context(), ch.ID, code)
	assert.ErrorIs(t, err, ErrOTPLocked)
}

// Akun yang tidak boleh dijawab sama seperti yang boleh, tetapi tidak dikirimi apa pun.
func TestKodeTidakDikirim(t *testing.T) {
	verified := func(role string) models.User {
		u := user("ada", role, true)
		u.IsVerified = true
		return u
	}
	for name, tc := range map[string]struct {
		user             models.User
		channel, purpose string
		admin            bool
	}{
		"akun nonaktif":                 {user("ada", models.RoleCustomer, false), models.ChannelEmail, PurposeReset, false},
		"email belum dikonfirmasi":      {user("ada", models.RoleCustomer, true), models.ChannelEmail, PurposeLogin, false},
		"admin tidak bisa tanpa password": {verified(models.RoleSuperadmin), models.ChannelEmail, PurposeLogin, true},
		"admin lewat halaman biasa":     {verified(models.RoleSuperadmin), models.ChannelEmail, PurposeReset, false},
		"nomor belum terverifikasi":     {verified(models.RoleCustomer), models.ChannelWhatsApp, PurposeLogin, false},
	} {
		t.Run(name, func(t *testing.T) {
			a, codes, _, _ := withCodes(t, tc.user)
			ch, err := a.RequestCode(t.Context(), tc.user.Email, tc.channel, tc.purpose, tc.admin)
			require.NoError(t, err)
			assert.Len(t, ch.ID, 36)
			assert.Empty(t, codes.codes)
		})
	}
}

func TestResetPasswordDenganKode(t *testing.T) {
	u := user("ada", models.RoleCustomer, true)
	u.IsVerified = true
	a, codes, mail, box := withCodes(t, u)
	ch, err := a.RequestCode(t.Context(), u.Email, models.ChannelEmail, PurposeReset, false)
	require.NoError(t, err)
	code := receive(t, box)
	_, err = a.VerifyCode(t.Context(), ch.ID, code)
	assert.ErrorIs(t, err, ErrOTPInvalid, "kode reset tidak bisa dipakai masuk")

	done := make(chan struct{})
	codes.On("SetPassword", "ada", mock.Anything).Return(nil)
	mail.On("SendNotification", u.Email, "ada", mock.Anything, mock.Anything).Run(func(mock.Arguments) { close(done) }).Return(nil)
	_, err = a.ResetPasswordWithCode(t.Context(), ch.ID, code, "password-baru-1")
	require.NoError(t, err)
	<-done
}

func TestBrowserBaruMemintaKode(t *testing.T) {
	u := user("ada", models.RoleCustomer, true)
	u.PasswordHash = hashOf(t, password)
	a, _, _, box := withCodes(t, u)

	s, err := a.Login(t.Context(), u.Email, password, false)
	require.NoError(t, err)
	require.NotNil(t, s.Challenge, "browser baru belum mendapat sesi")
	assert.Empty(t, s.AccessToken)
	s, err = a.VerifyCode(t.Context(), s.Challenge.ID, receive(t, box))
	require.NoError(t, err)

	device, err := a.DeviceToken(s.User)
	require.NoError(t, err)
	s, err = a.Login(t.Context(), u.Email, password, false, device)
	require.NoError(t, err)
	assert.Nil(t, s.Challenge)
	assert.NotEmpty(t, s.AccessToken)

	changed := time.Now().Add(time.Hour)
	u.PasswordChangedAt = &changed
	assert.False(t, a.knownDevice(u, device), "ganti password membuat browser dikenali ulang")
}

func (m *mailMock) SendAttachment(to, name, subject, body, filename string, data []byte) error {
	return m.Called(to, name, subject, filename).Error(0)
}
