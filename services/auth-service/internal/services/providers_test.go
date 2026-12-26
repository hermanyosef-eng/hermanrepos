package services

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
)

type mailbox struct {
	Mailer
	to, subject, body string
}

func (m *mailbox) SendText(to, subject, body string) error {
	m.to, m.subject, m.body = to, subject, body
	return nil
}

// Setiap penyedia mengirim ke server tiruan yang memeriksa bentuk request-nya.
func TestOTPWhatsApp(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/123/messages", r.URL.Path)
		assert.Equal(t, "Bearer token-uji", r.Header.Get("Authorization"))
		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{"messaging_product":"whatsapp","recipient_type":"individual","to":"6281234567890","type":"template",
			"template":{"name":"otp","language":{"code":"id"},"components":[
				{"type":"body","parameters":[{"type":"text","text":"123456"}]},
				{"type":"button","sub_type":"url","index":"0","parameters":[{"type":"text","text":"123456"}]}]}}`, string(body))
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"error":{"code":131026,"message":"+6281234567890 tidak bisa dihubungi"}}`)
	}))
	defer srv.Close()
	p := NewOTPProvider(config.OTP{Provider: "whatsapp", WhatsAppPhoneID: "123", WhatsAppToken: "token-uji", WhatsAppTemplate: "otp"}, nil, "id", false).(whatsAppOTP)
	assert.Equal(t, "whatsapp", p.PhoneChannel())
	p.baseURL = srv.URL
	assert.NoError(t, p.SendPhone(t.Context(), "6281234567890", "123456"))
	status = http.StatusBadRequest
	err := p.SendPhone(t.Context(), "6281234567890", "123456")
	assert.ErrorContains(t, err, "131026")
	assert.NotContains(t, err.Error(), "6281234567890", "nomor tidak ikut tercatat di log")
}

func TestOTPTwilio(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/2010-04-01/Accounts/AC1/Messages.json", r.URL.Path)
		user, pass, _ := r.BasicAuth()
		assert.Equal(t, "AC1:rahasia", user+":"+pass)
		assert.Equal(t, "+61412345678", r.FormValue("To"))
		assert.Equal(t, "+61400000000", r.FormValue("From"))
		assert.Contains(t, r.FormValue("Body"), "Your LockinSpace code is 123456")
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	p := NewOTPProvider(config.OTP{Provider: "twilio", TwilioSID: "AC1", TwilioToken: "rahasia", TwilioFrom: "+61400000000"}, nil, "en", false).(twilioOTP)
	p.baseURL = srv.URL
	assert.Equal(t, "sms", p.PhoneChannel())
	assert.NoError(t, p.SendPhone(t.Context(), "61412345678", "123456"))
}

func TestOTPEmailMengikutiBahasaDeployment(t *testing.T) {
	for locale, want := range map[string]string{"id": "Kode verifikasi", "ja": "確認コード", "en": "verification code", "fr": "verification code"} {
		box := &mailbox{}
		require.NoError(t, NewOTPProvider(config.OTP{Provider: "mock"}, box, locale, true).SendEmail(t.Context(), "a@test.local", "Raka", "654321"))
		assert.Contains(t, box.subject, want, locale)
		assert.Contains(t, box.body, "654321")
		assert.Contains(t, box.body, "Raka")
	}
	assert.Empty(t, NewOTPProvider(config.OTP{Provider: "mock"}, nil, "id", false).PhoneChannel(), "simulasi ditutup di luar development")
}

func TestRekeningMidtrans(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/account_validation", r.URL.Path)
		assert.Equal(t, "bca", r.URL.Query().Get("bank"))
		assert.Equal(t, "1234567890", r.URL.Query().Get("account"))
		user, _, _ := r.BasicAuth()
		assert.Equal(t, "iris-uji", user)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "acc-1", "account_name": "RAKA PRATAMA", "account_no": "1234567890", "bank_name": "bca"})
	}))
	defer srv.Close()
	p := NewPaymentProvider(config.Payment{Provider: "midtrans", MidtransIrisKey: "iris-uji", MidtransIrisURL: srv.URL})
	q := BankQuery{"ID", "BCA", "1234567890", "Raka"}
	got, err := p.VerifyBankAccount(t.Context(), q)
	require.NoError(t, err)
	assert.Equal(t, BankCheck{"RAKA PRATAMA", "acc-1", true}, got, "nama pemilik berasal dari bank, bukan dari akun")

	status = http.StatusBadRequest
	_, err = p.VerifyBankAccount(t.Context(), q)
	assert.ErrorAs(t, err, new(InvalidError))
	status = http.StatusServiceUnavailable
	_, err = p.VerifyBankAccount(t.Context(), q)
	assert.Error(t, err)
	assert.NotErrorAs(t, err, new(InvalidError), "gangguan di Midtrans bukan salah nomor rekening")
}

// Xendit dan Stripe tidak mengonfirmasi nama pemilik rekening, jadi rekeningnya tidak boleh ditandai terverifikasi.
func TestRekeningBelumTerverifikasi(t *testing.T) {
	for _, name := range []string{"xendit", "stripe"} {
		s, store, _ := newIdentity(t)
		s.payments = NewPaymentProvider(config.Payment{Provider: name})
		_, err := s.LinkBankAccount(t.Context(), ownerID, "BCA", "1234567890")
		require.NoError(t, err)
		assert.False(t, store.accounts[0].IsVerified, name)
	}
}

func TestRekeningMengikutiNegaraAkun(t *testing.T) {
	s, store, _ := newIdentity(t)
	japan := "JP"
	u := store.users[ownerID]
	u.RegisteredCountry = &japan
	store.users[ownerID] = u
	_, err := s.LinkBankAccount(t.Context(), ownerID, "BCA", "1234567890")
	assert.ErrorIs(t, err, ErrBankUnknown)
	_, err = s.LinkBankAccount(t.Context(), ownerID, "JP_MUFG", "123-1234567")
	assert.NoError(t, err)
	_, err = s.LinkBankAccount(t.Context(), ownerID, "JP_MUFG", "1234567")
	assert.ErrorContains(t, err, "10 digit")
}
