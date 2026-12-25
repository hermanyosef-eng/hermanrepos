//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sitePage struct {
	Slug      string  `json:"slug"`
	Locale    string  `json:"locale"`
	Title     string  `json:"title"`
	HTML      string  `json:"html"`
	UpdatedBy *string `json:"updated_by"`
	Editor    *string `json:"updated_by_name"`
}

func TestHalamanSitus(t *testing.T) {
	admin := superadmin(t)
	require.Len(t, get[[]sitePage](t, "/admin/pages", admin.Token), 21, "isi bawaan: 3 halaman x 7 bahasa")
	assert.Equal(t, "ar", get[sitePage](t, "/pages/privacy?locale=ar", "").Locale)
	assert.Equal(t, "en", get[sitePage](t, "/pages/privacy?locale=es", "").Locale, "bahasa yang belum ada memakai versi Inggris")

	in := map[string]string{"locale": "id", "title": "Bantuan Baru", "content": "Halo **semua**"}
	call(t, http.StatusUnauthorized, http.MethodPut, "/admin/pages/faqs", "", in)
	for _, role := range []string{"customer", "spaceowner"} {
		call(t, http.StatusForbidden, http.MethodPut, "/admin/pages/faqs", register(t, role).Token, in)
	}
	call(t, http.StatusNotFound, http.MethodPut, "/admin/pages/help", admin.Token, in) // sudah digabung ke faqs
	saved := decode[sitePage](t, call(t, http.StatusOK, http.MethodPut, "/admin/pages/faqs", admin.Token, in))
	assert.Equal(t, admin.User.ID, *saved.UpdatedBy)
	require.NotNil(t, saved.Editor)
	assert.Equal(t, admin.User.FullName, *saved.Editor)

	p := get[sitePage](t, "/pages/faqs?locale=id", "")
	assert.Equal(t, "Bantuan Baru", p.Title)
	assert.Contains(t, p.HTML, "<strong>semua</strong>")
	assert.NotEqual(t, "Bantuan Baru", get[sitePage](t, "/pages/faqs?locale=en", "").Title, "bahasa lain tidak ikut berubah")
	assert.Len(t, get[[]sitePage](t, "/admin/pages", admin.Token), 21, "halaman diperbarui, bukan ditambah")
}
