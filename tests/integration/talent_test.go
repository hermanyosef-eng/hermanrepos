//go:build integration

package integration

import (
	"bytes"
	"mime/multipart"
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
	Verified bool   `json:"verified"`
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
	// Tayang tanpa badge. Badge verified dibeli terpisah dari saldo.
	assert.False(t, get[talentDetail](t, "/talents/"+mine.Slug, "").Verified)
	fees := "/admin/talents/fees"
	call(t, http.StatusForbidden, http.MethodPut, fees, talent.Token, map[string]any{"currency": "IDR", "amount": 75_000})
	call(t, http.StatusUnprocessableEntity, http.MethodPut, fees, admin.Token, map[string]any{"currency": "IDR", "amount": 10_000})
	call(t, http.StatusOK, http.MethodPut, fees, admin.Token, map[string]any{"currency": "IDR", "amount": 75_000})
	assert.EqualValues(t, 75_000, get[struct {
		Amount int64 `json:"amount"`
	}](t, "/talent/fee", talent.Token).Amount)

	pay := func(want int, amount int64) {
		call(t, want, http.MethodPost, "/talent/verification", talent.Token, map[string]int64{"amount": amount})
	}
	pay(http.StatusConflict, 50_000) // tarif lama
	pay(http.StatusConflict, 75_000) // saldo kosong
	topup(t, talent, 100_000)
	pay(http.StatusOK, 75_000)
	pay(http.StatusConflict, 75_000) // masih berlaku
	assert.Equal(t, []money{{"IDR", 25_000}}, get[balance](t, "/users/me/balance", talent.Token).Balances)

	public := get[talentDetail](t, "/talents/"+mine.Slug, "")
	assert.True(t, public.Verified)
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

	// Ulasan hanya setelah job berlangsung, dari customer job itu, dan satu per customer.
	review1 := "/jobs/" + job.ID + "/review"
	stars := func(n int) map[string]any { return map[string]any{"rating": n, "comment": "Hasilnya rapi"} }
	call(t, http.StatusConflict, http.MethodPost, review1, customer.Token, stars(5))
	later := decode[talentJob](t, call(t, http.StatusCreated, http.MethodPost, path, customer.Token,
		map[string]any{"package_id": mine.Packages[1].ID, "job_date": at(0).AddDate(0, 0, -2).Format(time.DateOnly)}))
	call(t, http.StatusOK, http.MethodPatch, "/talent/me/jobs/"+later.ID+"/status", talent.Token, map[string]string{"status": "CONFIRMED"})
	call(t, http.StatusOK, http.MethodPatch, "/talent/me/jobs/"+later.ID+"/status", talent.Token, map[string]string{"status": "COMPLETED"})
	review2 := "/jobs/" + later.ID + "/review"
	call(t, http.StatusNotFound, http.MethodPost, review2, other.Token, stars(5))
	call(t, http.StatusUnprocessableEntity, http.MethodPost, review2, customer.Token, map[string]any{"rating": 5, "comment": "WA 0812 3456 7890"})
	call(t, http.StatusOK, http.MethodPost, review2, customer.Token, stars(1))
	call(t, http.StatusOK, http.MethodPost, review2, customer.Token, stars(5))
	rated := get[struct {
		Points  int64 `json:"points"`
		Count   int64 `json:"review_count"`
		Top     bool  `json:"is_top"`
		Reviews []struct {
			Comment string `json:"comment"`
		} `json:"reviews"`
	}](t, "/talents/"+mine.Slug, "")
	assert.EqualValues(t, 10, rated.Points, "satu customer satu ulasan, yang terbaru")
	assert.EqualValues(t, 1, rated.Count)
	assert.True(t, rated.Top)
	require.Len(t, rated.Reviews, 1)

	// Ulasan yang disembunyikan admin hilang dari profil dan poinnya.
	moderate := "/admin/talents/reviews/" + later.ID + "/status"
	call(t, http.StatusForbidden, http.MethodPatch, moderate, customer.Token, map[string]string{"status": "HIDDEN", "reason": "x"})
	call(t, http.StatusUnprocessableEntity, http.MethodPatch, moderate, admin.Token, map[string]string{"status": "HIDDEN"})
	call(t, http.StatusOK, http.MethodPatch, moderate, admin.Token, map[string]string{"status": "HIDDEN", "reason": "Tidak pantas"})
	type points struct {
		Points  int64 `json:"points"`
		Reviews []any `json:"reviews"`
	}
	hidden := get[points](t, "/talents/"+mine.Slug, "")
	assert.Zero(t, hidden.Points)
	assert.Empty(t, hidden.Reviews)
	call(t, http.StatusOK, http.MethodPatch, moderate, admin.Token, map[string]string{"status": "VISIBLE"})
	assert.EqualValues(t, 10, get[points](t, "/talents/"+mine.Slug, "").Points)

	// Certified hanya setelah admin menyetujui, dan file sertifikatnya privat.
	var certificateBody bytes.Buffer
	form := multipart.NewWriter(&certificateBody)
	require.NoError(t, form.WriteField("title", "Sertifikasi Fotografer"))
	require.NoError(t, form.WriteField("issuer", "Lembaga Uji"))
	part, err := form.CreateFormFile("file", "sertifikat.png")
	require.NoError(t, err)
	_, err = part.Write(png)
	require.NoError(t, err)
	require.NoError(t, form.Close())
	req, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1/talent/certificates", &certificateBody)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+talent.Token)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)

	type certified struct {
		Certified    bool `json:"is_certified"`
		Certificates []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"certificates"`
	}
	pending := get[certified](t, "/talent/me", talent.Token)
	require.Len(t, pending.Certificates, 1)
	assert.Empty(t, get[certified](t, "/talents/"+mine.Slug, "").Certificates, "yang belum disetujui tidak tampil publik")
	certificate := pending.Certificates[0].ID
	file := func(token string) int {
		req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1/talent-certificates/"+certificate+"/file", nil)
		require.NoError(t, err)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	assert.Equal(t, http.StatusUnauthorized, file(""))
	assert.Equal(t, http.StatusNotFound, file(other.Token))
	assert.Equal(t, http.StatusOK, file(talent.Token))
	assert.Equal(t, http.StatusOK, file(admin.Token))

	decide := "/admin/talents/certificates/" + certificate + "/status"
	call(t, http.StatusForbidden, http.MethodPatch, decide, talent.Token, map[string]string{"status": "APPROVED"})
	call(t, http.StatusOK, http.MethodPatch, decide, admin.Token, map[string]string{"status": "APPROVED"})
	badge := get[certified](t, "/talents/"+mine.Slug, "")
	assert.True(t, badge.Certified)
	require.Len(t, badge.Certificates, 1)
	call(t, http.StatusOK, http.MethodPatch, decide, admin.Token, map[string]string{"status": "REJECTED", "reason": "Sudah kedaluwarsa"})
	assert.False(t, get[certified](t, "/talents/"+mine.Slug, "").Certified)

	call(t, http.StatusNotFound, http.MethodPatch, "/jobs/"+job.ID+"/cancel", other.Token, nil)
	call(t, http.StatusOK, http.MethodPatch, "/jobs/"+job.ID+"/cancel", customer.Token, nil)

	// Akun dinonaktifkan: profilnya ikut turun.
	setActive(t, talent.User.ID, false)
	call(t, http.StatusNotFound, http.MethodGet, "/talents/"+mine.Slug, "", nil)
}
