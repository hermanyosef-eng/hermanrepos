package handlers

import (
	"net/url"
	"strconv"
	"strings"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

const (
	maxCount = 100_000       // batas kapasitas, durasi, dan halaman
	maxPrice = 1_000_000_000 // sama dengan batas harga saat mendaftarkan space
)

// searchFilter membaca query GET /spaces. ok bernilai false kalau sort tidak dikenal.
func searchFilter(q url.Values) (f repository.Filter, ok bool) {
	f = repository.Filter{
		Query:       strings.TrimSpace(q.Get("q")),
		Category:    q.Get("category"),
		City:        strings.TrimSpace(q.Get("city")),
		Country:     strings.ToUpper(strings.TrimSpace(q.Get("country"))),
		MinPrice:    number(q, "min_price", maxPrice),
		MaxPrice:    number(q, "max_price", maxPrice),
		MinDuration: number(q, "min_duration", maxCount),
		MinCapacity: number(q, "min_capacity", maxCount),
		Hours:       number(q, "hours", maxCount),
		Sort:        q.Get("sort"),
	}
	// Rentang harga tanpa lokasi dibaca sebagai Rupiah, supaya 100 dolar tidak dianggap lebih murah dari Rp50.000.
	if f.Country == "" && f.City == "" && (f.MinPrice > 0 || f.MaxPrice > 0) {
		f.Country = models.DefaultCountry
	}
	if f.Sort == "" {
		f.Sort = repository.SortNewest
	}
	return f, repository.ValidSort(f.Sort)
}

// number membatasi ke 0..limit supaya nilai aneh tidak sampai ke database.
func number(q url.Values, key string, limit int) int {
	n, _ := strconv.Atoi(q.Get(key))
	return min(max(n, 0), limit)
}
