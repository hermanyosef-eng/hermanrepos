package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckSecrets(t *testing.T) {
	strong := strings.Repeat("k", 40)
	const weakDB, strongDB = "postgres://u:pendek@db/x", "postgres://u:cukup-panjang-sekali@db/x"
	check := func(env, db, secret string) error { return checkSecrets(env, db, map[string]string{"JWT_SECRET": secret}) }

	assert.Error(t, check("development", weakDB, ""))
	assert.Error(t, check("development", weakDB, "pendek"))
	assert.NoError(t, check("development", weakDB, strong))
	assert.Error(t, check("production", strongDB, "change_this_to_a_long_random_secret_in_production"))
	assert.NoError(t, check("production", strongDB, strong))
	err := check("production", weakDB, strong)
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "pendek@", "password tidak boleh ikut tercatat di log")
}

func TestLoadGagalTanpaSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	_, err := Load()
	assert.ErrorContains(t, err, "JWT_SECRET")
}
