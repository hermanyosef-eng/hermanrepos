// Package services berisi proses di luar CRUD biasa, saat ini seeding data demo.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

type seedFile struct {
	ProviderID string `json:"provider_id"`
	Spaces     []struct {
		Slug         string `json:"slug"`
		CategorySlug string `json:"category_slug"`
		models.SpaceInput
		Tile *models.LandingTile `json:"tile"`
	} `json:"spaces"`
	Highlights []models.Highlight `json:"highlights"`
}

// Seed memuat data demo. Aman diulang: space dengan slug yang sudah ada dilewati,
// dan highlight hanya diisi saat tabelnya kosong.
func Seed(ctx context.Context, repo *repository.Repo, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f seedFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	cats, err := repo.Categories(ctx, models.CategoryFilter{})
	if err != nil {
		return err
	}
	catID := map[string]string{}
	for _, c := range cats {
		catID[c.Slug] = c.ID
	}
	added := 0
	for _, s := range f.Spaces {
		s.CategoryID = catID[s.CategorySlug]
		// Data demo tunduk pada aturan yang sama dengan listing provider.
		if errs := s.Validate(); len(errs) > 0 {
			return fmt.Errorf("seed %q: %v", s.Slug, errs)
		}
		space, err := repo.CreateSpace(ctx, f.ProviderID, s.Slug, true, s.SpaceInput)
		if errors.Is(err, repository.ErrDuplicate) {
			// Space demo dari versi sebelum ada jam operasional: lengkapi jadwalnya saja.
			old, err := repo.BySlug(ctx, s.Slug)
			if err != nil {
				return err
			}
			if len(old.OperatingHours) == 0 {
				if err := repo.ReplaceHours(ctx, old.ID, s.Timezone, s.OperatingHours); err != nil {
					return fmt.Errorf("seed jam operasional %q: %w", s.Slug, err)
				}
			}
			if old.Latitude == nil && s.Latitude != nil {
				if err := repo.SetLocation(ctx, old.ID, "", s.Location); err != nil {
					return fmt.Errorf("seed lokasi %q: %w", s.Slug, err)
				}
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("seed %q: %w", s.Slug, err)
		}
		added++
		if s.Tile != nil {
			s.Tile.SpaceID = space.ID
			if _, err := repo.SaveTile(ctx, *s.Tile); err != nil {
				return fmt.Errorf("seed tile %q: %w", s.Slug, err)
			}
		}
	}
	existing, err := repo.Highlights(ctx, true)
	if err != nil {
		return err
	}
	if len(existing) == 0 {
		for _, h := range f.Highlights {
			if _, err := repo.CreateHighlight(ctx, h); err != nil {
				return err
			}
		}
	}
	slog.Info("seed selesai", "space_baru", added)
	return nil
}
