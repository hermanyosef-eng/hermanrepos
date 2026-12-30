package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var regionKeys = []string{"APP_COUNTRY", "APP_CURRENCY", "APP_PHONE_PREFIX", "APP_DEFAULT_LOCALE", "APP_TIMEZONE", "APP_DEPLOYMENT_MODE"}

func regionFrom(t *testing.T, env map[string]string) (Region, error) {
	t.Helper()
	for _, k := range regionKeys {
		t.Setenv(k, env[k])
	}
	return LoadRegion()
}

func TestLoadRegion(t *testing.T) {
	for name, tc := range map[string]struct {
		env  map[string]string
		want Region
	}{
		"kosong berarti Indonesia":      {nil, Region{"ID", "IDR", "+62", "id", ModeRegional, "Asia/Jakarta"}},
		"cukup APP_COUNTRY":             {map[string]string{"APP_COUNTRY": "au"}, Region{"AU", "AUD", "+61", "en", ModeRegional, "Australia/Sydney"}},
		"lengkap":                       {map[string]string{"APP_COUNTRY": "JP", "APP_CURRENCY": "JPY", "APP_PHONE_PREFIX": "+81", "APP_DEFAULT_LOCALE": "ja", "APP_DEPLOYMENT_MODE": "regional"}, Region{"JP", "JPY", "+81", "ja", ModeRegional, "Asia/Tokyo"}},
		"bahasa boleh beda dari negara": {map[string]string{"APP_COUNTRY": "JP", "APP_DEFAULT_LOCALE": "en", "APP_DEPLOYMENT_MODE": "global"}, Region{"JP", "JPY", "+81", "en", ModeGlobal, "Asia/Tokyo"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := regionFrom(t, tc.env)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	for key, env := range map[string]map[string]string{
		"APP_COUNTRY":         {"APP_COUNTRY": "US"},
		"APP_CURRENCY":        {"APP_COUNTRY": "AU", "APP_CURRENCY": "IDR"},
		"APP_PHONE_PREFIX":    {"APP_COUNTRY": "AU", "APP_PHONE_PREFIX": "+62"},
		"APP_DEFAULT_LOCALE":  {"APP_DEFAULT_LOCALE": "xx"},
		"APP_TIMEZONE":        {"APP_COUNTRY": "AU", "APP_TIMEZONE": "Asia/Jakarta"},
		"APP_DEPLOYMENT_MODE": {"APP_DEPLOYMENT_MODE": "lokal"},
	} {
		t.Run("ditolak "+key, func(t *testing.T) {
			_, err := regionFrom(t, env)
			assert.ErrorContains(t, err, key)
		})
	}
}

func TestBiayaAdminDanPajakPerNegara(t *testing.T) {
	t.Cleanup(func() { _ = loadFees() })
	fees := func() (out [][2]float64) {
		for _, code := range []string{"ID", "AU", "JP"} {
			c, _ := CountryByCode(code)
			out = append(out, [2]float64{float64(c.CustomerAdminFee), c.TaxRate})
		}
		return out
	}
	_, err := regionFrom(t, nil)
	require.NoError(t, err)
	assert.Equal(t, [][2]float64{{5000, 0.11}, {2, 0.10}, {200, 0.10}}, fees())

	t.Setenv("CUSTOMER_ADMIN_FEE_ID", "7500")
	t.Setenv("TAX_RATE_JP", "0.08")
	_, err = regionFrom(t, nil)
	require.NoError(t, err)
	assert.Equal(t, [][2]float64{{7500, 0.11}, {2, 0.10}, {200, 0.08}}, fees())

	for key, value := range map[string]string{"CUSTOMER_ADMIN_FEE_ID": "-1", "CUSTOMER_ADMIN_FEE_AU": "2.5", "TAX_RATE_ID": "11", "TAX_RATE_AU": "NaN"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			_, err := regionFrom(t, nil)
			assert.ErrorContains(t, err, key)
		})
	}
}

func TestNegaraYangDilayani(t *testing.T) {
	regional, global := Region{Country: "AU", Mode: ModeRegional}, Region{Country: "AU", Mode: ModeGlobal}
	assert.Equal(t, "AU", regional.EnabledCodes())
	assert.Equal(t, "AU, ID, JP, MY, SG", global.EnabledCodes(), "negaranya sendiri di urutan pertama")
	assert.False(t, regional.Allows("ID"))
	assert.True(t, global.Allows("ID"))
	assert.False(t, global.Allows("US"))
}

func TestRegionSamaDiSemuaService(t *testing.T) {
	mine, err := os.ReadFile("region.go")
	require.NoError(t, err)
	for _, service := range []string{"space-service", "booking-service"} {
		other, err := os.ReadFile(filepath.Join("..", "..", "..", service, "internal", "config", "region.go"))
		require.NoError(t, err)
		assert.Equal(t, string(mine), string(other), service)
	}
}
