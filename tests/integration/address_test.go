//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

type region struct {
	ID          string `json:"id"`
	City        string `json:"location_city"`
	Country     string `json:"country"`
	Province    string `json:"province_state"`
	Regency     string `json:"regency_district"`
	Subdistrict string `json:"subdistrict"`
	Postal      string `json:"postal_code"`
	POBox       string `json:"po_box"`
	Timezone    string `json:"timezone"`
	Title       string `json:"title"`
	Media       []any  `json:"media"`
}

func TestAlamatTigaNegara(t *testing.T) {
	for _, want := range []region{
		{Country: "ID", Province: "Jawa Barat", Regency: "Kota Bandung", City: "Bandung", Subdistrict: "Coblong", Postal: "40132", POBox: "PO Box 1234", Timezone: "Asia/Jakarta"},
		{Country: "AU", Province: "QLD", Regency: "Fortitude Valley", City: "Fortitude Valley", Postal: "4006", Timezone: "Australia/Brisbane"},
		{Country: "JP", Province: "東京都", Regency: "渋谷区", City: "渋谷区", Postal: "150-0001", Timezone: "Asia/Tokyo"},
	} {
		s := newSpace(t, registerIn(t, "PROVIDER", want.Country), 0, map[string]any{
			"location_city": "", "country": want.Country, "province_state": want.Province, "regency_district": want.Regency,
			"subdistrict": want.Subdistrict, "postal_code": want.Postal, "po_box": want.POBox, "timezone": want.Timezone,
		})
		want.ID, want.Title = s.ID, "Ruang Uji"
		got := get[region](t, "/spaces/"+s.Slug, "")
		assert.Len(t, got.Media, 6)
		got.Media = nil
		assert.Equal(t, want, got)

		found := false
		for _, x := range get[[]region](t, "/spaces?country="+want.Country, "") {
			assert.Equal(t, want.Country, x.Country)
			found = found || x.ID == s.ID
		}
		assert.True(t, found, "filter country=%s", want.Country)
		assert.Len(t, get[[]region](t, "/spaces?country="+want.Country+"&q="+want.Postal+"%27%20OR%201=1", ""), 0)
	}
	assert.Empty(t, get[[]region](t, "/spaces?country=%27%20OR%201=1%20--", ""))
}

func TestPatchSpace(t *testing.T) {
	owner := register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	path := "/spaces/" + s.ID
	call(t, http.StatusUnauthorized, http.MethodPatch, path, "", map[string]string{"title": "Dibajak"})
	call(t, http.StatusForbidden, http.MethodPatch, path, register(t, "RENTER").Token, map[string]string{"title": "Dibajak"})
	call(t, http.StatusNotFound, http.MethodPatch, path, register(t, "PROVIDER").Token, map[string]string{"title": "Dibajak"})

	got := decode[region](t, call(t, http.StatusOK, http.MethodPatch, path, owner.Token, map[string]string{"title": "Nama Lain"}))
	assert.Equal(t, "Nama Lain", got.Title)
	assert.Equal(t, "Bandung", got.City, "kolom lain tetap")
	assert.Equal(t, "ID", got.Country)
	assert.Len(t, got.Media, 6)

	// Formulir edit mengirim kota lama sebagai regency_district, tanpa rincian lain.
	got = decode[region](t, call(t, http.StatusOK, http.MethodPatch, path, owner.Token, map[string]string{"country": "ID", "regency_district": "Bandung"}))
	assert.Equal(t, "Bandung", got.City)

	// Pindah negara ditolak walaupun alamat dan zona waktunya cocok.
	e := call(t, http.StatusForbidden, http.MethodPatch, path, owner.Token, map[string]string{
		"country": "JP", "province_state": "大阪府", "regency_district": "大阪市北区", "postal_code": "5300001", "timezone": "Asia/Tokyo"})
	assert.Equal(t, "COUNTRY_LOCKED", e.code())
	assert.Equal(t, "ID", get[region](t, "/spaces/"+s.Slug, "").Country)

	japan := registerIn(t, "PROVIDER", "JP")
	s = newSpace(t, japan, 0, map[string]any{"country": "JP", "province_state": "大阪府", "regency_district": "大阪市北区", "postal_code": "5300001"})
	assert.Equal(t, "530-0001", get[region](t, "/spaces/"+s.Slug, "").Postal)
	call(t, http.StatusUnprocessableEntity, http.MethodPut, "/provider/spaces/"+s.ID+"/operating-hours", japan.Token, map[string]any{
		"timezone": "Asia/Jakarta", "operating_hours": []map[string]any{{"day_of_week": 1, "open_time": "09:00", "close_time": "21:00"}}})
}
