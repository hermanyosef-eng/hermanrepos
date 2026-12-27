package services

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
)

const seedDir = "../../../../docs/seed/"

func readSeed(t *testing.T, name string, out any) {
	t.Helper()
	raw, err := os.ReadFile(seedDir + name)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, out))
}

// Pemilik space demo harus superadmin dari simulation.json, dan setiap space lolos aturan yang sama dengan listing biasa.
// Room, is_spaceowner, dan negara akun di database diperiksa TestSeedDemo di tests/integration.
func TestSeedPunyaPemilik(t *testing.T) {
	var data seedFile
	readSeed(t, "seed_data.json", &data)
	var accounts struct {
		Users []struct {
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"users"`
	}
	readSeed(t, SimulationFile, &accounts)
	owner := false
	for _, u := range accounts.Users {
		owner = owner || u.Email == data.Owner && u.Role == "superadmin"
	}
	assert.True(t, owner, "pemilik space demo tidak ada di simulation.json")
	assert.NotEmpty(t, data.Prefix)

	require.NotEmpty(t, data.Spaces)
	slugs := map[string]bool{}
	for _, s := range data.Spaces {
		assert.False(t, slugs[s.Slug], "slug ganda: %s", s.Slug)
		slugs[s.Slug] = true
		s.CategoryID = "00000000-0000-4000-8000-0000000000aa"
		assert.Empty(t, s.Validate(), s.Slug)
		assert.Equal(t, "ID", s.Country, s.Slug)
	}
	assert.True(t, models.CountryEnabled("ID"))
}

// Semua isi simulasi lolos aturan formulirnya, room-nya memakai kategori yang tersedia, dan banner serta lowongannya memuat contoh kedaluwarsa.
func TestSimulasiValid(t *testing.T) {
	now := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC)
	f, err := readSimulation(seedDir+SimulationFile, now)
	require.NoError(t, err)
	require.Len(t, f.Spaces, 2)
	known := map[string]bool{}
	for _, k := range f.Categories {
		known[k.Slug] = true
	}
	for _, s := range f.Spaces {
		assert.True(t, known[s.CategorySlug], s.Slug)
		assert.NotNil(t, s.Latitude, s.Slug)
		for _, r := range s.Rooms {
			assert.True(t, known[r.Category], r.Name)
		}
	}
	// Ulasannya merujuk space yang ada, memuat rating 2 sampai 5, dan menyisakan dua space tanpa ulasan.
	var demo seedFile
	readSeed(t, "seed_data.json", &demo)
	fresh, ratings, reviewIDs := map[string]bool{}, map[int]bool{}, map[string]bool{}
	for _, s := range demo.Spaces {
		fresh[s.Slug] = true
	}
	for _, s := range f.Spaces {
		fresh[s.Slug] = true
	}
	for _, v := range f.Reviews {
		assert.Contains(t, fresh, v.Space)
		assert.False(t, reviewIDs[v.ID], v.ID)
		fresh[v.Space], ratings[v.Rating], reviewIDs[v.ID] = false, true, true
	}
	assert.Subset(t, slices.Collect(maps.Keys(ratings)), []int{2, 3, 4, 5})
	maps.DeleteFunc(fresh, func(_ string, unreviewed bool) bool { return !unreviewed })
	assert.Equal(t, map[string]bool{"putih-polos": true, "meja-kriya": true}, fresh)
	require.Len(t, f.Banners, 3)
	assert.True(t, f.Banners[0].EndsAt.After(now))
	assert.True(t, f.Banners[2].EndsAt.Before(now))
	require.Len(t, f.Careers, 2)
	assert.True(t, f.Careers[1].ExpiresAt.Before(now))
	for _, b := range f.Banners {
		_, err := os.Stat("../../../../frontend/public" + b.ImageURL)
		assert.NoError(t, err, b.Title)
	}
}
