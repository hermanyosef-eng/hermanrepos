package services

import (
	"encoding/json"
	"os"
	"testing"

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

// Pemilik space demo harus akun demo space owner, dan setiap space lolos aturan yang sama dengan listing biasa.
// Room, is_spaceowner, dan negara akun di database diperiksa TestSeedDemo di tests/integration.
func TestSeedPunyaPemilik(t *testing.T) {
	var data seedFile
	readSeed(t, "seed_data.json", &data)
	var accounts struct {
		Users []struct {
			ID    string `json:"id"`
			Role  string `json:"role"`
			Brand string `json:"owner_display_name"`
		} `json:"users"`
	}
	readSeed(t, "seed_users.json", &accounts)
	found := false
	for _, u := range accounts.Users {
		if u.ID == data.ProviderID {
			found = true
			assert.Equal(t, "PROVIDER", u.Role)
			assert.NotEmpty(t, u.Brand)
		}
	}
	assert.True(t, found, "provider_id tidak ada di seed_users.json")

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
