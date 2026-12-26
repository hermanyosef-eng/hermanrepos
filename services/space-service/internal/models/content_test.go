package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLocationValidate(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		name string
		l    Location
		ok   bool
	}{
		{"kosong", Location{}, true},
		{"Jakarta", Location{f(-6.2), f(106.8), ""}, true},
		{"titik 0,0 sah", Location{f(0), f(0), ""}, true},
		{"batas", Location{f(-90), f(180), ""}, true},
		{"latitude saja", Location{f(-6.2), nil, ""}, false},
		{"longitude saja", Location{nil, f(106.8), ""}, false},
		{"latitude kelewat", Location{f(90.1), f(0), ""}, false},
		{"longitude kelewat", Location{f(0), f(-180.1), ""}, false},
		{"hanya tautan", Location{nil, nil, "https://maps.app.goo.gl/abc"}, true},
		{"tautan asing", Location{nil, nil, "https://evil.test/maps"}, false},
	} {
		assert.Equal(t, tc.ok, len(tc.l.Validate()) == 0, tc.name)
	}
}

func TestValidMapsURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"https://maps.app.goo.gl/abc":                   true,
		"https://www.google.com/maps?q=-6.2615,106.8106": true,
		"https://maps.app.goo.gl/":                      false,
		"https://goo.gl/maps/abc":                       false,
		"https://www.google.com/mapsabc":                false,
		"https://www.google.com/maps/place/x/@-6,106":   true,
		"https://google.co.id/maps":                     false,
		"https://maps.google.com/?q=-6,106":             false,
		"http://www.google.com/maps":                    false,
		"javascript:alert(1)":                           false,
		"https://www.google.com/url?q=https://evil.test": false,
		"https://google.com.evil.test/maps":             false,
		"https://maps.google.com@evil.test/maps":        false,
		"https://goo.gl/abc":                            false,
	} {
		assert.Equal(t, ok, ValidMapsURL(raw), raw)
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Cara booking ruang!": "cara-booking-ruang", "  Promo 50% & bonus  ": "promo-50-bonus", "???": "",
		strings.Repeat("a", 99) + " b": strings.Repeat("a", 99),
	} {
		assert.Equal(t, want, Slugify(in))
	}
}

func TestBlogInputValidate(t *testing.T) {
	valid := BlogInput{Title: " Cara booking ", Category: "artikel", Content: "Isi", Status: PostDraft}
	in := valid
	assert.Empty(t, in.Validate())
	assert.Equal(t, "cara-booking", in.Slug)
	for name, change := range map[string]func(*BlogInput){
		"judul pendek":    func(b *BlogInput) { b.Title = "ab" },
		"slug salah":      func(b *BlogInput) { b.Slug = "Cara Booking" },
		"slug tak bisa dibuat": func(b *BlogInput) { b.Title = "???" },
		"kategori asing":  func(b *BlogInput) { b.Category = "promo" },
		"isi kosong":      func(b *BlogInput) { b.Content = " " },
		"cover berbahaya": func(b *BlogInput) { b.CoverURL = "javascript:alert(1)" },
		"status asing":    func(b *BlogInput) { b.Status = "publish" },
	} {
		in := valid
		change(&in)
		assert.NotEmpty(t, in.Validate(), name)
	}
}
