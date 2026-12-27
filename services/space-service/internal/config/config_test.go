package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/geoip"
)

func load(t *testing.T, extra map[string]string) (Config, error) {
	t.Helper()
	env := map[string]string{
		"APP_ENV": "development", "PORT": "1", "DATABASE_URL": "postgres://u@db/x", "JWT_SECRET": strings.Repeat("k", 40),
		"BOOKING_SERVICE_URL": "http://b", "AUTH_SERVICE_URL": "http://a", "PUBLIC_API_URL": "http://api", "PUBLIC_APP_URL": "http://app", "UPLOAD_DIR": "/data",
		"APP_COUNTRY": "", "APP_CURRENCY": "", "APP_PHONE_PREFIX": "", "APP_DEFAULT_LOCALE": "", "APP_TIMEZONE": "", "APP_DEPLOYMENT_MODE": "",
		"STORAGE_PROVIDER": "", "CMS_PROVIDER": "", "TRUST_PROXY_HEADERS": "true", "GEOIP_DB_PATH": "", "DEV_DEFAULT_COUNTRY": "",
	}
	for k, v := range extra {
		env[k] = v
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
	return Load()
}

func TestGeoIPMengikutiModeDeployment(t *testing.T) {
	c, err := load(t, map[string]string{"APP_COUNTRY": "AU"})
	require.NoError(t, err)
	assert.Equal(t, "AU", c.Geo.Fixed, "instance regional hanya menampilkan space negaranya")
	assert.False(t, c.Geo.TrustHeaders)

	c, err = load(t, map[string]string{"APP_COUNTRY": "JP", "APP_DEPLOYMENT_MODE": "global"})
	require.NoError(t, err)
	assert.Equal(t, geoip.Options{TrustHeaders: true, DevCountry: "JP"}, c.Geo)
}

func TestPenyediaTidakDikenalDitolak(t *testing.T) {
	c, err := load(t, nil)
	require.NoError(t, err)
	assert.Equal(t, "local", c.CMSProvider)
	assert.Equal(t, "local", c.Media.Kind)
	_, err = load(t, map[string]string{"CMS_PROVIDER": "drupal"})
	assert.ErrorContains(t, err, "CMS_PROVIDER")
	_, err = load(t, map[string]string{"STORAGE_PROVIDER": "s3"})
	assert.ErrorContains(t, err, "S3_")
}
