package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsianTalentMenolakKontak(t *testing.T) {
	ok := TalentInput{Name: "DJ  Sari", Headline: "MC acara", Categories: []string{"mc-moderator", "tak-dikenal"}, Cities: []string{"Jakarta", "jakarta"}}
	assert.Empty(t, ok.Normalize())
	assert.Equal(t, "DJ Sari", ok.Name)
	assert.Equal(t, []string{"mc-moderator"}, ok.Categories)
	assert.Equal(t, []string{"Jakarta"}, ok.Cities)

	bad := TalentInput{Name: "Sari", Bio: "WA saya 0812 3456 7890", Categories: []string{"other"}, Cities: []string{"Bandung"}}
	assert.Len(t, bad.Normalize(), 1)
	assert.NotEmpty(t, (&PackageInput{Title: "Paket", Description: "email sari@contoh.com", Price: 1, DurationHours: 1}).Normalize())
	assert.NotEmpty(t, (&PackageInput{Title: "Paket", Price: 0, DurationHours: 100}).Normalize())
	assert.NotEmpty(t, (&JobInput{Date: "2020-01-01"}).Normalize("2030-01-01"))
}

func TestLinkPortofolioHanyaDomainYangDiizinkan(t *testing.T) {
	assert.Empty(t, (&PortfolioLinkInput{URL: "https://youtu.be/aqz-KE-bpKQ"}).Normalize())
	for _, url := range []string{"http://youtu.be/x", "https://youtube.com.jahat.test/x", "https://wa.me/628111", "javascript:alert(1)", "https://a@instagram.com/x"} {
		assert.NotEmpty(t, (&PortfolioLinkInput{URL: url}).Normalize(), url)
	}
}
