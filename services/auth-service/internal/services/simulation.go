package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// simulationFile dibaca juga oleh space-service dan booking-service, masing-masing bagiannya sendiri.
const simulationFile = "simulation.json"

type simulation struct {
	Password string                     `json:"password"`
	Users    []models.SimulationAccount `json:"users"`
}

// readSimulation memeriksa akun dengan aturan yang sama seperti formulir, lalu menyiapkan KYC untuk space owner.
func readSimulation(path string) (f simulation, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return f, fmt.Errorf("%s: %w", path, err)
	}
	if !models.ValidPassword(f.Password) {
		return f, errors.New("password simulasi harus 8 sampai 72 karakter")
	}
	admin := ""
	for i := range f.Users {
		u := &f.Users[i]
		u.Email = models.NormalizeLogin(u.Email)
		if u.Username = models.NormalizeLogin(u.Username); !models.ValidUsername(u.Username) {
			return f, fmt.Errorf("seed %q: username tidak valid", u.Email)
		}
		var problem string
		if u.Phone, problem = models.NormalizePhone("ID", u.Phone); problem != "" {
			return f, fmt.Errorf("seed %q: %s", u.Email, problem)
		}
		if u.Role == models.RoleSuperadmin {
			admin = u.Email
		}
		if u.IDNumber == "" {
			continue
		}
		in := models.KYCInput{Country: "ID", DocumentType: models.DocKTP, IDNumber: u.IDNumber,
			IDDocument: "ktp", SelfieWithID: "selfie", Photo360: []string{"depan", "kiri", "kanan"}}
		if errs := in.Normalize(); len(errs) > 0 {
			return f, fmt.Errorf("seed %q: %s", u.Email, strings.Join(errs, "; "))
		}
		u.Reviewer = admin
		u.KYC = &models.KYC{Country: in.Country, DocumentType: in.DocumentType, IDNumber: in.IDNumber}
	}
	return f, nil
}

// SeedSimulation memuat akun simulasi untuk testing. Hanya dijalankan lewat "server seed", tidak saat service dimulai.
func (a *Auth) SeedSimulation(ctx context.Context, repo *repository.Users) error {
	if a.cfg.Env == "production" {
		return errors.New("data simulasi tidak boleh dibuat di production")
	}
	if models.HomeCountry() != "ID" {
		slog.Warn("data simulasi dilewati: isinya hanya ada untuk Indonesia")
		return nil
	}
	dir := filepath.Dir(a.cfg.SeedFile)
	f, err := readSimulation(filepath.Join(dir, simulationFile))
	if err != nil {
		return err
	}
	photo, err := os.ReadFile(filepath.Join(dir, "kyc-contoh.jpg"))
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(f.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	added := 0
	for _, u := range f.Users {
		created, err := repo.SeedSimulation(ctx, u, string(hash), func(userID string, k *models.KYC) error {
			urls := make([]string, 5)
			for i, name := range []string{"ktp", "selfie", "depan", "kiri", "kanan"} {
				file := fmt.Sprintf("%s_contoh-identitas-simulasi-%s.jpg", userID, name)
				if err := a.kycFiles.Put(ctx, file, bytes.NewReader(photo), int64(len(photo)), "image/jpeg"); err != nil {
					return err
				}
				urls[i] = KYCFilePath + file
			}
			k.IDDocumentURL, k.SelfieWithIDURL, k.Photo360URL = urls[0], urls[1], urls[2:]
			return nil
		})
		if err != nil {
			return fmt.Errorf("seed %q: %w", u.Email, err)
		}
		if created {
			added++
		}
	}
	slog.Info("seed simulasi selesai", "akun_baru", added, "akun_total", len(f.Users))
	return nil
}
