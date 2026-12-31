//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type faq struct {
	ID        string  `json:"id"`
	Locale    string  `json:"locale"`
	Category  string  `json:"category"`
	Question  string  `json:"question"`
	HTML      string  `json:"html"`
	ImageURL  *string `json:"image_url"`
	Order     int     `json:"display_order"`
	UpdatedBy *string `json:"updated_by"`
}

func TestFAQ(t *testing.T) {
	admin := superadmin(t)
	const path = "/admin/faqs"
	for _, token := range []string{"", register(t, "customer").Token, register(t, "spaceowner").Token} {
		call(t, http.StatusNotFound, http.MethodGet, path, token, nil)
		call(t, http.StatusNotFound, http.MethodPost, path, token, map[string]string{})
	}

	// Isi awalnya berasal dari FAQ lama di site_pages, ditambah pertanyaan pembayaran.
	for _, locale := range []string{"en", "id", "ja", "zh", "fr", "de", "ar"} {
		list := get[[]faq](t, "/faqs?locale="+locale, "")
		require.Len(t, list, 18, locale)
		assert.Equal(t, locale, list[0].Locale)
		assert.Equal(t, "Payment", list[0].Category)
		assert.Contains(t, list[0].HTML, "<p>")
		assert.NotContains(t, list[0].Question, "#")
	}
	assert.Equal(t, "en", get[[]faq](t, "/faqs?locale=es", "")[0].Locale, "bahasa yang belum ada memakai versi Inggris")

	add := func(category, question, answer string) faq {
		return decode[faq](t, call(t, http.StatusCreated, http.MethodPost, path, admin.Token,
			map[string]string{"locale": "id", "category": category, "question": question, "answer": answer}))
	}
	promo := add("General", "Apakah ada diskon 100%_gratis?", "Tidak. Lihat **promo** di halaman utama.")
	assert.Equal(t, 18, get[[]faq](t, path+"?locale=id", admin.Token)[18].Order, "pertanyaan baru masuk di urutan terakhir")
	assert.Equal(t, admin.User.ID, *promo.UpdatedBy)

	find := func(q, category string) (out []string) {
		for _, f := range get[[]faq](t, "/faqs?"+url.Values{"locale": {"id"}, "q": {q}, "category": {category}}.Encode(), "") {
			out = append(out, f.Question)
		}
		return out
	}
	assert.Equal(t, []string{promo.Question}, find("PROMO diskon", ""))
	assert.Equal(t, []string{promo.Question}, find("%_", ""), "% bukan wildcard")
	assert.Equal(t, []string{promo.Question}, find("0%_g", ""))
	assert.Empty(t, find("' OR 1=1 --", ""))
	assert.Empty(t, find("promo", "Booking"))
	assert.Len(t, find("", "Booking"), 3)

	status, e := uploadFile(t, gatewayURL, path+"/image", admin.Token, "a.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	require.Equal(t, http.StatusUnsupportedMediaType, status)
	assert.Equal(t, "FAQ_IMAGE_TYPE", e.code())
	status, e = uploadFile(t, gatewayURL, path+"/image", admin.Token, "a.png", pngOf(t, 60, 40))
	require.Equal(t, http.StatusCreated, status, e.Message)
	img := decode[faq](t, e).ImageURL
	patch := func(change map[string]any) faq {
		return decode[faq](t, call(t, http.StatusOK, http.MethodPatch, path+"/"+promo.ID, admin.Token, change))
	}
	assert.Equal(t, img, patch(map[string]any{"image_url": img, "display_order": 0}).ImageURL)
	assert.Equal(t, promo.ID, get[[]faq](t, "/faqs?locale=id", "")[1].ID, "urutan yang sama memakai waktu dibuat")
	patch(map[string]any{"is_active": false})
	assert.Empty(t, find("promo", ""))
	call(t, http.StatusOK, http.MethodDelete, path+"/"+promo.ID, admin.Token, nil)
	assert.Len(t, get[[]faq](t, path+"?locale=id", admin.Token), 18)
}
