//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpaceTerkunciKeNegaraPengunjung(t *testing.T) {
	type listing struct{ ID, Country string }
	bySlug := map[string]space{
		"ID": newSpace(t, register(t, "PROVIDER"), 0),
		"AU": newSpace(t, registerIn(t, "PROVIDER", "AU"), 0, map[string]any{"country": "AU", "province_state": "NSW", "regency_district": "Newtown", "postal_code": "2042"}),
		"JP": newSpace(t, registerIn(t, "PROVIDER", "JP"), 0, map[string]any{"country": "JP", "province_state": "東京都", "regency_district": "新宿区", "postal_code": "160-0022"}),
	}
	admin := superadmin(t).Token
	for _, s := range bySlug {
		call(t, http.StatusOK, http.MethodPut, "/admin/landing-tiles", admin, map[string]any{"space_id": s.ID, "col_span": 1, "row_span": 1, "is_visible": true})
	}

	for visitor, own := range bySlug {
		for _, path := range []string{"/spaces", "/spaces?country=AU", "/spaces?country=JP&sort=price_asc", "/cities"} {
			list := getFrom[[]listing](t, visitor, path)
			assert.NotEmpty(t, list, "%s dari %s", path, visitor)
			for _, x := range list {
				assert.Equal(t, visitor, x.Country, "%s dari %s", path, visitor)
			}
		}
		tiles := getFrom[[]struct{ Space listing }](t, visitor, "/landing/tiles")
		assert.NotEmpty(t, tiles)
		for _, x := range tiles {
			assert.Equal(t, visitor, x.Space.Country, "tile dari %s", visitor)
		}
		for country, s := range bySlug {
			want := http.StatusNotFound
			if s.ID == own.ID {
				want = http.StatusOK
			}
			callFrom(t, visitor, want, "/spaces/"+s.Slug+"?country="+country)
			callFrom(t, visitor, want, "/spaces/"+s.ID+"/rooms")
		}
	}

	assert.Empty(t, getFrom[[]listing](t, "US", "/spaces"))
	callFrom(t, "US", http.StatusNotFound, "/spaces/"+bySlug["ID"].Slug)
	for country, currency := range map[string]string{"ID": "IDR", "AU": "AUD", "JP": "JPY", "US": ""} {
		got := getFrom[struct {
			Country, Currency string
			Supported         bool
		}](t, country, "/geo/me")
		assert.Equal(t, []any{country, currency, currency != ""}, []any{got.Country, got.Currency, got.Supported})
	}

	seen := map[string]bool{}
	for _, page := range []string{"1", "2", "3", "4", "5", "6"} {
		for _, s := range get[[]listing](t, "/admin/spaces?page="+page, admin) {
			seen[s.Country] = true
		}
	}
	assert.Equal(t, map[string]bool{"ID": true, "AU": true, "JP": true}, seen, "admin melihat semua negara")
	call(t, http.StatusOK, http.MethodGet, "/provider/spaces", registerIn(t, "PROVIDER", "AU").Token, nil)
}
