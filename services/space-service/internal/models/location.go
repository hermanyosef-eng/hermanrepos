package models

import (
	"net/url"
	"regexp"
	"strings"
)

// Location adalah titik space di peta. Semua field opsional, tetapi koordinat harus diisi berpasangan.
type Location struct {
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	GoogleMapsURL string   `json:"google_maps_url" binding:"max=2048"`
}

func (l *Location) Validate() []string {
	var errs []string
	l.GoogleMapsURL = strings.TrimSpace(l.GoogleMapsURL)
	switch {
	case (l.Latitude == nil) != (l.Longitude == nil):
		errs = append(errs, "Latitude dan longitude harus diisi keduanya")
	case l.Latitude != nil && (*l.Latitude < -90 || *l.Latitude > 90 || *l.Longitude < -180 || *l.Longitude > 180):
		errs = append(errs, "Latitude harus -90 sampai 90 dan longitude -180 sampai 180")
	}
	if l.GoogleMapsURL != "" && !ValidMapsURL(l.GoogleMapsURL) {
		errs = append(errs, "Tautan harus dari Google Maps, misalnya https://maps.app.goo.gl/...")
	}
	return errs
}

var googleHostRe = regexp.MustCompile(`^(www\.|maps\.)?google\.(com|co\.id)$`)

// ValidMapsURL menolak alamat selain Google Maps, karena link ini dibuka langsung oleh customer.
func ValidMapsURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || len(raw) > 2048 {
		return false
	}
	switch host := strings.ToLower(u.Host); {
	case host == "maps.app.goo.gl":
		return true
	case host == "goo.gl", googleHostRe.MatchString(host) && !strings.HasPrefix(host, "maps."):
		return u.Path == "/maps" || strings.HasPrefix(u.Path, "/maps/")
	default:
		return googleHostRe.MatchString(host)
	}
}
