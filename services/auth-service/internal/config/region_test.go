package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var regionKeys = []string{"APP_COUNTRY", "APP_CURRENCY", "APP_PHONE_PREFIX", "APP_DEFAULT_LOCALE", "APP_DEPLOYMENT_MODE"}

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
		"kosong berarti Indonesia":      {nil, Region{"ID", "IDR", "+62", "id", ModeRegional}},
		"cukup APP_COUNTRY":             {map[string]string{"APP_COUNTRY": "au"}, Region{"AU", "AUD", "+61", "en", ModeRegional}},
		"lengkap":                       {map[string]string{"APP_COUNTRY": "JP", "APP_CURRENCY": "JPY", "APP_PHONE_PREFIX": "+81", "APP_DEFAULT_LOCALE": "ja", "APP_DEPLOYMENT_MODE": "regional"}, Region{"JP", "JPY", "+81", "ja", ModeRegional}},
		"bahasa boleh beda dari negara": {map[string]string{"APP_COUNTRY": "JP", "APP_DEFAULT_LOCALE": "en", "APP_DEPLOYMENT_MODE": "global"}, Region{"JP", "JPY", "+81", "en", ModeGlobal}},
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
		"APP_DEPLOYMENT_MODE": {"APP_DEPLOYMENT_MODE": "lokal"},
	} {
		t.Run("ditolak "+key, func(t *testing.T) {
			_, err := regionFrom(t, env)
			assert.ErrorContains(t, err, key)
		})
	}
}

func TestNegaraYangDilayani(t *testing.T) {
	regional, global := Region{Country: "AU", Mode: ModeRegional}, Region{Country: "AU", Mode: ModeGlobal}
	assert.Equal(t, "AU", regional.EnabledCodes())
	assert.Equal(t, "AU, ID, JP", global.EnabledCodes(), "negaranya sendiri di urutan pertama")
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
