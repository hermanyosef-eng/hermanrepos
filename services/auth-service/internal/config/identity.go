package config

import (
	"encoding/hex"
	"fmt"
	"strings"

	"lockinspace/auth-service/internal/security"
)

// exampleIdentityKey adalah kunci contoh di .env.example, hanya untuk development.
const exampleIdentityKey = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

// identityKeys memeriksa KTP_ENCRYPTION_KEY dan NIK_HASH_PEPPER. Pesan error tidak pernah memuat isinya.
func identityKeys(env, key, pepper string) (security.Keys, error) {
	raw, err := hex.DecodeString(key)
	if err != nil || len(raw) != 32 {
		return security.Keys{}, fmt.Errorf("KTP_ENCRYPTION_KEY harus 64 karakter hex (openssl rand -hex 32)")
	}
	if len(pepper) < minSecret {
		return security.Keys{}, fmt.Errorf("NIK_HASH_PEPPER minimal %d karakter", minSecret)
	}
	if env == "production" && (key == exampleIdentityKey || strings.Contains(pepper, "change_this")) {
		return security.Keys{}, fmt.Errorf("KTP_ENCRYPTION_KEY dan NIK_HASH_PEPPER harus nilai acak, bukan contoh, saat APP_ENV=production")
	}
	return security.Keys{File: raw, Pepper: []byte(pepper)}, nil
}
