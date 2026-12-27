package handlers

import (
	"math"
	"net/url"
	"strconv"
	"strings"

	"lockinspace/space-service/internal/repository"
)

const (
	maxCount = 100_000       // batas kapasitas, durasi, dan halaman
	maxPrice = 1_000_000_000 // sama dengan batas harga saat mendaftarkan space
)

// searchFilter membaca query GET /spaces. ok bernilai false kalau sort tidak dikenal.
// Negaranya dari IP pengunjung; ?country= sengaja tidak dibaca supaya tidak bisa dipakai melihat negara lain.
func searchFilter(q url.Values, country string) (f repository.Filter, ok bool) {
	f = repository.Filter{
		Query:       strings.TrimSpace(q.Get("q")),
		Category:    q.Get("category"),
		City:        strings.TrimSpace(q.Get("city")),
		Country:     country,
		MinPrice:    number(q, "min_price", maxPrice),
		MaxPrice:    number(q, "max_price", maxPrice),
		MinDuration: number(q, "min_duration", maxCount),
		MinCapacity: number(q, "min_capacity", maxCount),
		MinRating:   rating(q),
		Hours:       number(q, "hours", maxCount),
		Sort:        q.Get("sort"),
	}
	if f.Sort == "" {
		f.Sort = repository.SortNewest
	}
	return f, repository.ValidSort(f.Sort)
}

// rating membaca min_rating, 0 sampai 5. Yang bukan angka berarti tidak difilter.
func rating(q url.Values) float64 {
	n, _ := strconv.ParseFloat(q.Get("min_rating"), 64)
	if math.IsNaN(n) {
		return 0
	}
	return min(max(n, 0), 5)
}

// number membatasi ke 0..limit supaya nilai aneh tidak sampai ke database.
func number(q url.Values, key string, limit int) int {
	n, _ := strconv.Atoi(q.Get(key))
	return min(max(n, 0), limit)
}
