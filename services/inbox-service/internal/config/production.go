package config

import (
	"fmt"
	"net/url"
	"strings"
)

const minSecret = 32

// checkSecrets menghentikan service sejak awal kalau secret-nya lemah. Di production, nilai contoh dari .env.example dan
// password database yang pendek juga ditolak. Pesannya hanya menyebut nama variabel, bukan isinya.
func checkSecrets(env, databaseURL string, secrets map[string]string) error {
	if len(secrets["JWT_SECRET"]) < minSecret {
		return fmt.Errorf("JWT_SECRET minimal %d karakter", minSecret)
	}
	if env != "production" {
		return nil
	}
	for name, value := range secrets {
		if len(value) < minSecret || strings.Contains(value, "change_this") || strings.Contains(value, "dummy") {
			return fmt.Errorf("%s harus nilai acak minimal %d karakter saat APP_ENV=production", name, minSecret)
		}
	}
	u, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL tidak valid") // Error aslinya memuat URL beserta password.
	}
	if pass, _ := u.User.Password(); len(pass) < 12 {
		return fmt.Errorf("password database minimal 12 karakter saat APP_ENV=production")
	}
	return nil
}
