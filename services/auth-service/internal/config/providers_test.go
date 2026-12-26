package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPenyediaDipilihDariEnv(t *testing.T) {
	id, au := Region{Country: "ID", Mode: ModeRegional}, Region{Country: "AU", Mode: ModeRegional}
	for name, tc := range map[string]struct {
		region Region
		env    string
		vars   map[string]string
		want   string // kosong berarti gagal
	}{
		"bawaan":                       {id, "development", nil, "dummy"},
		"dummy ditolak di production":  {id, "production", nil, ""},
		"midtrans":                     {id, "production", map[string]string{"PAYMENT_PROVIDER": "midtrans", "MIDTRANS_IRIS_API_KEY": "k"}, "midtrans"},
		"midtrans tanpa kunci":         {id, "development", map[string]string{"PAYMENT_PROVIDER": "midtrans"}, ""},
		"midtrans dengan kunci contoh": {id, "development", map[string]string{"PAYMENT_PROVIDER": "midtrans", "MIDTRANS_IRIS_API_KEY": "your_midtrans_iris_api_key"}, ""},
		"midtrans di Australia":        {au, "development", map[string]string{"PAYMENT_PROVIDER": "midtrans", "MIDTRANS_IRIS_API_KEY": "k"}, ""},
		"xendit di mode global":        {Region{Country: "ID", Mode: ModeGlobal}, "development", map[string]string{"PAYMENT_PROVIDER": "xendit"}, ""},
		"stripe di Australia":          {au, "production", map[string]string{"PAYMENT_PROVIDER": "stripe"}, "stripe"},
		"tidak dikenal":                {id, "development", map[string]string{"PAYMENT_PROVIDER": "paypal"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			for _, k := range []string{"PAYMENT_PROVIDER", "MIDTRANS_IRIS_API_KEY", "MIDTRANS_PRODUCTION"} {
				t.Setenv(k, tc.vars[k])
			}
			p, err := loadPayment(tc.region, tc.env)
			if tc.want == "" {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, p.Provider)
		})
	}
}

func TestOTPDipilihDariEnv(t *testing.T) {
	keys := []string{"OTP_PROVIDER", "WHATSAPP_PHONE_NUMBER_ID", "WHATSAPP_ACCESS_TOKEN", "WHATSAPP_OTP_TEMPLATE", "TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN", "TWILIO_FROM_NUMBER"}
	load := func(vars map[string]string) (OTP, error) {
		for _, k := range keys {
			t.Setenv(k, vars[k])
		}
		return loadOTP()
	}
	o, err := load(nil)
	assert.NoError(t, err)
	assert.Equal(t, "mock", o.Provider)
	_, err = load(map[string]string{"OTP_PROVIDER": "whatsapp", "WHATSAPP_PHONE_NUMBER_ID": "1", "WHATSAPP_ACCESS_TOKEN": "t"})
	assert.ErrorContains(t, err, "WHATSAPP_OTP_TEMPLATE")
	_, err = load(map[string]string{"OTP_PROVIDER": "twilio", "TWILIO_ACCOUNT_SID": "AC1", "TWILIO_AUTH_TOKEN": "t", "TWILIO_FROM_NUMBER": "+1"})
	assert.NoError(t, err)
	_, err = load(map[string]string{"OTP_PROVIDER": "pigeon"})
	assert.ErrorContains(t, err, "OTP_PROVIDER")
}
