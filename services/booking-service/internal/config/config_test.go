package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPenyediaPembayaran(t *testing.T) {
	base := map[string]string{
		"APP_ENV": "development", "EVIDENCE_DIR": "evidence", "PORT": "1", "DATABASE_URL": "postgres://u:cukup-panjang-sekali@db/x", "JWT_SECRET": strings.Repeat("k", 40),
		"SPACE_SERVICE_URL": "http://s", "AUTH_SERVICE_URL": "http://a", "PUBLIC_APP_URL": "http://app", "RABBITMQ_URL": "amqp://r", "BOOKING_HOLD_MINUTES": "15",
		"PAYMENT_GATEWAY_URL": "", "PUBLIC_PAYMENT_URL": "", "PAYMENT_WEBHOOK_SECRET": "", "PAYMENT_PROVIDER": "", "MIDTRANS_PRODUCTION": "",
		"MIDTRANS_SERVER_KEY": "", "XENDIT_SECRET_KEY": "", "XENDIT_CALLBACK_TOKEN": "", "STRIPE_SECRET_KEY": "", "STRIPE_WEBHOOK_SECRET": "",
		"APP_COUNTRY": "", "APP_CURRENCY": "", "APP_PHONE_PREFIX": "", "APP_DEFAULT_LOCALE": "", "APP_TIMEZONE": "", "APP_DEPLOYMENT_MODE": "",
	}
	for name, tc := range map[string]struct {
		env  map[string]string
		want string // penyedia, atau potongan pesan error kalau fail
		fail bool
	}{
		"dummy":                   {map[string]string{"PAYMENT_GATEWAY_URL": "http://m", "PUBLIC_PAYMENT_URL": "http://p", "PAYMENT_WEBHOOK_SECRET": "x"}, "dummy", false},
		"dummy tanpa secret":      {map[string]string{"PAYMENT_GATEWAY_URL": "http://m", "PUBLIC_PAYMENT_URL": "http://p"}, "PAYMENT_WEBHOOK_SECRET", true},
		"dummy di production":     {map[string]string{"APP_ENV": "production"}, "simulasi", true},
		"midtrans di production":  {map[string]string{"APP_ENV": "production", "PAYMENT_PROVIDER": "midtrans", "MIDTRANS_SERVER_KEY": "k"}, "midtrans", false},
		"xendit tanpa token":      {map[string]string{"PAYMENT_PROVIDER": "xendit", "XENDIT_SECRET_KEY": "k"}, "XENDIT_CALLBACK_TOKEN", true},
		"xendit di Jepang":        {map[string]string{"APP_COUNTRY": "JP", "PAYMENT_PROVIDER": "xendit"}, "rupiah", true},
		"stripe di Jepang":        {map[string]string{"APP_COUNTRY": "JP", "PAYMENT_PROVIDER": "stripe", "STRIPE_SECRET_KEY": "k", "STRIPE_WEBHOOK_SECRET": "w"}, "stripe", false},
		"mata uang negara lain":   {map[string]string{"APP_COUNTRY": "AU", "APP_CURRENCY": "JPY"}, "APP_CURRENCY", true},
	} {
		t.Run(name, func(t *testing.T) {
			for k, v := range base {
				t.Setenv(k, v)
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			c, err := Load()
			if tc.fail {
				assert.ErrorContains(t, err, tc.want)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, c.Payment.Provider)
		})
	}
}
