package handlers

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/repository"
)

func parse(t *testing.T, raw string) (repository.Filter, bool) {
	t.Helper()
	q, err := url.ParseQuery(raw)
	require.NoError(t, err)
	return searchFilter(q, "ID")
}

func TestSearchFilterLengkap(t *testing.T) {
	f, ok := parse(t, "q=+drum+&category=music-studio&city=+Bandung+&min_price=100000&max_price=250000&min_duration=2&min_capacity=5&min_rating=4.5&hours=3&sort=price_asc")
	assert.True(t, ok)
	assert.Equal(t, repository.Filter{
		Query: "drum", Category: "music-studio", City: "Bandung", Country: "ID", MinPrice: 100_000, MaxPrice: 250_000,
		MinDuration: 2, MinCapacity: 5, MinRating: 4.5, Hours: 3, Sort: "price_asc",
	}, f)
}

func TestSearchFilterKosong(t *testing.T) {
	f, ok := parse(t, "")
	assert.True(t, ok)
	assert.Equal(t, repository.Filter{Country: "ID", Sort: repository.SortNewest}, f)
}

func TestSearchFilterHarga(t *testing.T) {
	for raw, want := range map[string][2]int{
		"min_price=150000":                     {150_000, 0},
		"max_price=150000":                     {0, 150_000},
		"min_price=-5&max_price=abc":           {0, 0},
		"min_price=850000&max_price=850000":    {850_000, 850_000}, // di atas batas angka lain (100.000)
		"max_price=99999999999":                {0, 1_000_000_000},
		"max_price=99999999999999999999999999": {0, 1_000_000_000}, // melewati int64
	} {
		f, ok := parse(t, raw)
		assert.True(t, ok, raw)
		assert.Equal(t, want, [2]int{f.MinPrice, f.MaxPrice}, raw)
	}
}

func TestSearchFilterRating(t *testing.T) {
	for raw, want := range map[string]float64{"4": 4, "4.5": 4.5, "0": 0, "-1": 0, "9": 5, "abc": 0, "NaN": 0, "Inf": 5, "1e999": 5} {
		f, ok := parse(t, "min_rating="+raw)
		assert.True(t, ok, raw)
		assert.Equal(t, want, f.MinRating, raw)
	}
}

func TestSearchFilterSort(t *testing.T) {
	for _, sort := range []string{"newest", "price_asc", "price_desc", "capacity_asc", "capacity_desc", "rating_desc"} {
		f, ok := parse(t, "sort="+sort)
		assert.True(t, ok, sort)
		assert.Equal(t, sort, f.Sort)
	}
	for _, sort := range []string{"harga", "PRICE_ASC", "price_per_hour;DROP TABLE spaces"} {
		_, ok := parse(t, url.Values{"sort": {sort}}.Encode())
		assert.False(t, ok, sort)
	}
}

func TestNegaraDariKlienDiabaikan(t *testing.T) {
	for _, raw := range []string{"country=AU", "country=jp&max_price=100", "country=", "country=ID&country=AU", "city=Sydney"} {
		f, _ := parse(t, raw)
		assert.Equal(t, "ID", f.Country, raw)
	}
}
