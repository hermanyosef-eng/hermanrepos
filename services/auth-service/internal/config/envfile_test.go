package config

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readEnv(t *testing.T, name string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("../../../../" + name)
	require.NoError(t, err)
	out := map[string]string{}
	for line := range strings.Lines(string(raw)) {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok && !strings.HasPrefix(key, "#") {
			out[key] = value
		}
	}
	return out
}

// Template tiap negara harus langsung bisa dipakai: wilayahnya cocok dan tidak ada variabel yang tertinggal.
func TestTemplateEnvPerNegara(t *testing.T) {
	want := readEnv(t, ".env.example")
	for _, country := range []string{"ID", "AU", "JP"} {
		t.Run(country, func(t *testing.T) {
			env := readEnv(t, ".env.example."+strings.ToLower(country))
			for key := range want {
				assert.Contains(t, env, key)
			}
			assert.Len(t, env, len(want))
			for _, key := range append(regionKeys, "PAYMENT_PROVIDER", "OTP_PROVIDER") {
				t.Setenv(key, env[key])
			}
			r, err := LoadRegion()
			require.NoError(t, err)
			c, _ := CountryByCode(country)
			assert.Equal(t, Region{country, c.Currency, c.Phone.Prefix, c.Locale, ModeRegional, c.Timezones[0].Value}, r)
			_, err = loadPayment(r, "development")
			assert.NoError(t, err)
			_, err = loadOTP()
			assert.NoError(t, err)
		})
	}
}
