package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// SeedDemoUsers memuat akun demo dari file. Password-nya ada di repo, jadi ditolak di production.
func (a *Auth) SeedDemoUsers(ctx context.Context, path string) error {
	if a.cfg.Env == "production" {
		return errors.New("akun demo tidak boleh dibuat di production; set SEED_DEMO_DATA=false")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f struct {
		Users []struct {
			ID string `json:"id"`
			models.RegisterInput
			CustomerDisplayName string `json:"customer_display_name"`
			OldFullName         string `json:"old_full_name"`
		} `json:"users"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, u := range f.Users {
		if errs := u.Normalize(); len(errs) > 0 {
			return fmt.Errorf("seed %q: %v", u.Email, errs)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		acc := models.SeedAccount{ID: u.ID, FullName: u.FullName, Email: u.Email, Role: u.Role,
			OwnerDisplayName: u.OwnerDisplayName, CustomerDisplayName: u.CustomerDisplayName, OldFullName: u.OldFullName}
		if _, err = a.users.SeedAccount(ctx, acc, string(hash)); err == nil && acc.OldFullName != "" {
			err = a.users.RenameSeed(ctx, acc)
		}
		if err != nil {
			return fmt.Errorf("seed %q: %w", u.Email, err)
		}
	}
	slog.Info("seed akun demo selesai", "akun", len(f.Users))
	return nil
}

// SeedDefaultAccounts membuat akun admin, spaceowner, dan customer dari env jika belum ada.
// Password-nya mudah ditebak, jadi hanya berjalan saat APP_ENV=development.
func (a *Auth) SeedDefaultAccounts(ctx context.Context) error {
	if a.cfg.Env != "development" {
		return nil
	}
	for _, acc := range a.cfg.DefaultAccounts {
		if acc.Username == "" || acc.Password == "" {
			continue
		}
		username := models.NormalizeLogin(acc.Username)
		if !models.ValidUsername(username) {
			return fmt.Errorf("username akun default %q tidak valid", acc.Name)
		}
		seed := models.SeedAccount{FullName: acc.Name, Username: username, Email: username + "@lockinspace.test", Role: acc.Role,
			OwnerDisplayName: acc.OwnerName, CustomerDisplayName: acc.CustomerName, OldFullName: acc.OldName}
		if _, err := a.users.ByLogin(ctx, username); err == nil {
			if acc.OldName != "" {
				if err := a.users.RenameSeed(ctx, seed); err != nil {
					return err
				}
			}
			continue
		} else if !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(acc.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		created, err := a.users.SeedAccount(ctx, seed, string(hash))
		if err != nil {
			return fmt.Errorf("akun default %q: %w", username, err)
		}
		slog.Info("seed akun default", "username", username, "role", acc.Role, "dibuat", created)
	}
	return nil
}
