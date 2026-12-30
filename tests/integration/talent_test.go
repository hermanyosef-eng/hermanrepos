//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type talentDetail struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Status   string `json:"status"`
	PhotoURL string `json:"photo_url"`
	Packages []struct {
		ID       string `json:"id"`
		Price    int64  `json:"price"`
		Currency string `json:"currency"`
	} `json:"packages"`
}

type talentJob struct {
	ID     string `json:"id"`
	Price  int64  `json:"price"`
	Status string `json:"status"`
	Other  struct {
		Email string `json:"email"`
		Phone string `json:"phone"`
	} `json:"other"`
}

func TestAlurTalentDariDaftarSampaiJob(t *testing.T) {
	admin, talent, customer, other := superadmin(t), register(t, "RENTER"), register(t, "RENTER"), register(t, "RENTER")
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 1<<10)...)

	profile := map[string]any{"name": "Sari Foto", "headline": "Fotografer acara", "bio": "Foto panggung dan produk.", "categories": []string{"photographer"}, "cities": []string{"Jakarta"}}
	call(t, http.StatusUnauthorized, http.MethodPut, "/talent/me", "", profile)
	mine := decode[talentDetail](t, call(t, http.StatusOK, http.MethodPut, "/talent/me", talent.Token, profile))
	assert.Equal(t, "DRAFT", mine.Status)

	// Belum tayang: publik tidak bisa membacanya.
	call(t, http.StatusNotFound, http.MethodGet, "/talents/"+mine.Slug, "", nil)

	status, e := uploadFile(t, gatewayURL, "/talent/photo", talent.Token, "foto.png", png)
	require.Equal(t, http.StatusOK, status, e.Message)
	pkg := map[string]any{"title": "Paket Acara", "description": "4 jam foto", "price": 1_500_000, "duration_hours": 4}
	for range 3 {
		call(t, http.StatusOK, http.MethodPost, "/talent/packages", talent.Token, pkg)
	}
	call(t, http.StatusConflict, http.MethodPost, "/talent/packages", talent.Token, pkg)
	mine = get[talentDetail](t, "/talent/me", talent.Token)
	require.Len(t, mine.Packages, 3)
	assert.Equal(t, "IDR", mine.Packages[0].Currency)

	// Syarat ajukan: kontak terverifikasi dan identitas terkirim.
	call(t, http.StatusForbidden, http.MethodPost, "/talent/me/submit", talent.Token, nil)
	k := submitKYC(t, talent)
	verifyOTP(t, talent, "email", talent.User.Email)
	verifyOTP(t, talent, "whatsapp", "+6281234567890")
	call(t, http.StatusOK, http.MethodPost, "/talent/me/submit", talent.Token, nil)

	review := "/admin/talents/" + mine.ID + "/status"
	call(t, http.StatusForbidden, http.MethodPatch, review, talent.Token, map[string]string{"status": "PUBLISHED"})
	call(t, http.StatusForbidden, http.MethodPatch, review, admin.Token, map[string]string{"status": "PUBLISHED"}) // KYC belum diputuskan
	call(t, http.StatusOK, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", admin.Token, map[string]string{"status": "VERIFIED"})
	call(t, http.StatusOK, http.MethodPatch, review, admin.Token, map[string]string{"status": "PUBLISHED"})
	public := get[talentDetail](t, "/talents/"+mine.Slug, "")
	assert.Contains(t, public.PhotoURL, "/media/talent-")
	list := get[struct {
		Talents []struct {
			Slug string `json:"slug"`
		} `json:"talents"`
	}](t, "/talents?category=photographer&city=jakarta&max_price=2000000", "")
	assert.Contains(t, list.Talents, struct {
		Slug string `json:"slug"`
	}{mine.Slug})

	// Harga diambil dari paket, bukan dari client.
	date := time.Now().AddDate(0, 0, 14).Format(time.DateOnly)
	verifyOTP(t, customer, "email", customer.User.Email)
	in := map[string]any{"package_id": mine.Packages[0].ID, "job_date": date, "location": "Kemang", "price": 1}
	path := "/talents/" + mine.Slug + "/jobs"
	call(t, http.StatusConflict, http.MethodPost, path, talent.Token, in) // profil sendiri
	job := decode[talentJob](t, call(t, http.StatusCreated, http.MethodPost, path, customer.Token, in))
	assert.EqualValues(t, 1_500_000, job.Price)
	call(t, http.StatusConflict, http.MethodPost, path, customer.Token, in)

	// Kontak dan chat: tertutup sebelum diterima.
	chat := decode[struct {
		ID string `json:"id"`
	}](t, call(t, http.StatusOK, http.MethodPost, "/talents/"+mine.Slug+"/conversations", customer.Token, nil))
	messages := "/conversations/" + chat.ID + "/messages"
	number := map[string]string{"body": "nomor saya 0812 9999 8888"}
	call(t, http.StatusUnprocessableEntity, http.MethodPost, messages, customer.Token, number)
	call(t, http.StatusNotFound, http.MethodGet, messages, other.Token, nil)
	assert.Empty(t, get[[]talentJob](t, "/jobs", customer.Token)[0].Other.Email)
	assert.Empty(t, get[[]talentJob](t, "/jobs", other.Token))

	answer := "/talent/me/jobs/" + job.ID + "/status"
	call(t, http.StatusNotFound, http.MethodPatch, answer, customer.Token, map[string]string{"status": "CONFIRMED"})
	call(t, http.StatusOK, http.MethodPatch, answer, talent.Token, map[string]string{"status": "CONFIRMED"})
	assert.Equal(t, talent.User.Email, get[[]talentJob](t, "/jobs", customer.Token)[0].Other.Email)
	assert.Equal(t, customer.User.Email, get[[]talentJob](t, "/talent/me/jobs", talent.Token)[0].Other.Email)
	call(t, http.StatusCreated, http.MethodPost, messages, customer.Token, number)

	call(t, http.StatusNotFound, http.MethodPatch, "/jobs/"+job.ID+"/cancel", other.Token, nil)
	call(t, http.StatusOK, http.MethodPatch, "/jobs/"+job.ID+"/cancel", customer.Token, nil)

	// Akun dinonaktifkan: profilnya ikut turun.
	setActive(t, talent.User.ID, false)
	call(t, http.StatusNotFound, http.MethodGet, "/talents/"+mine.Slug, "", nil)
}
