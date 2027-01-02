//go:build integration

package integration

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// asVerified menjalankan f seolah identitas akun sudah disetujui, lalu mengembalikan keadaan semula. Dipakai helper
// yang hanya butuh space tayang, supaya test lain tetap bisa memakai owner yang belum terverifikasi.
func asVerified(t *testing.T, userID string, f func()) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), schemaDSN("auth"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	// Hanya boleh ada satu pengajuan aktif per akun: yang sudah ada dipinjam statusnya, kalau tidak ada dibuatkan sementara.
	var id, before string
	err = conn.QueryRow(t.Context(), `SELECT id::text, status FROM kyc_verifications WHERE user_id = $1 AND status <> 'REJECTED'`, userID).Scan(&id, &before)
	restore := `UPDATE kyc_verifications SET status = $2 WHERE id = $1`
	if errors.Is(err, pgx.ErrNoRows) {
		before, restore = "", `DELETE FROM kyc_verifications WHERE id = $1 AND $2 = ''`
		err = conn.QueryRow(t.Context(), `INSERT INTO kyc_verifications (user_id, id_number, id_document_url, selfie_with_id_url, photo_360_url, status)
			VALUES ($1, 'uji', '', '', '[]', 'VERIFIED') RETURNING id::text`, userID).Scan(&id)
	}
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), `UPDATE kyc_verifications SET status = 'VERIFIED' WHERE id = $1`, id)
	require.NoError(t, err)
	defer func() {
		_, err := conn.Exec(t.Context(), restore, id, before)
		require.NoError(t, err)
	}()
	f()
}

func TestMitraTanpaSpace(t *testing.T) {
	admin, guide := superadmin(t), register(t, "RENTER")
	call(t, http.StatusForbidden, http.MethodGet, "/host/experiences", guide.Token, nil)

	call(t, http.StatusOK, http.MethodPatch, "/users/me", guide.Token, map[string]string{"location": "Bandung", "phone": "0812 3456 7890"})
	verifyOTP(t, guide, "email", guide.User.Email)
	verifyOTP(t, guide, "whatsapp", "0812 3456 7890")
	k := submitKYC(t, guide)
	enable := func(token string, want int, caps ...string) envelope {
		return call(t, want, http.MethodPost, "/users/me/partner-capabilities", token,
			map[string]any{"owner_display_name": "Jalan Bareng Raka", "capabilities": caps})
	}
	enable(guide.Token, http.StatusUnprocessableEntity)
	enable(guide.Token, http.StatusUnprocessableEntity, "admin")
	reply := enable(guide.Token, http.StatusOK, "experiences")
	host := decode[account](t, reply)
	// Browser memilih menu dari user di jawaban sesi, bukan dari token.
	assert.Equal(t, []string{"experiences"}, decode[struct {
		User struct {
			Capabilities []string `json:"partner_capabilities"`
		} `json:"user"`
	}](t, reply).User.Capabilities)

	// Hanya experience: tanpa event, tanpa space, tetapi pendapatannya bisa dilihat.
	call(t, http.StatusOK, http.MethodGet, "/host/experiences", host.Token, nil)
	call(t, http.StatusOK, http.MethodGet, "/owner/finance", host.Token, nil)
	call(t, http.StatusForbidden, http.MethodGet, "/owner/events", host.Token, nil)
	call(t, http.StatusForbidden, http.MethodGet, "/owner/analytics", host.Token, nil)
	call(t, http.StatusForbidden, http.MethodGet, "/provider/spaces", host.Token, nil)
	me := get[struct {
		IsSpaceowner bool     `json:"is_spaceowner"`
		Capabilities []string `json:"partner_capabilities"`
	}](t, "/users/me", host.Token)
	assert.False(t, me.IsSpaceowner)
	assert.Equal(t, []string{"experiences"}, me.Capabilities)

	// Titik kumpul umum dengan koordinat, tanpa space sama sekali.
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 1<<10)...)
	status, up := uploadFile(t, gatewayURL, "/provider/media", host.Token, "foto.png", png)
	require.Less(t, status, 300, up.Message)
	e := decode[struct {
		ID       string   `json:"id"`
		Latitude *float64 `json:"latitude"`
	}](t, call(t, http.StatusCreated, http.MethodPost, "/host/experiences", host.Token, map[string]any{
		"title": "Jalan kaki Braga", "summary": "Sejarah Jalan Braga dalam dua jam", "description": "Berjalan menyusuri Braga sambil mendengar cerita gedung-gedungnya.",
		"city": "Bandung", "category": "culture", "duration_minutes": 120, "meeting_point_text": "Pintu utara Stasiun Bandung",
		"latitude": -6.9147, "longitude": 107.6024, "cover_image_url": decode[struct{ URL string }](t, up).URL,
		"open_price_per_person": 100000, "max_group_size": 8,
		"itinerary": []map[string]string{{"time_label": "09.00", "title": "Berkumpul", "description": "Perkenalan"}, {"time_label": "10.00", "title": "Selesai", "description": ""}},
	}))
	require.NotNil(t, e.Latitude)
	call(t, http.StatusOK, http.MethodPost, "/host/experiences/"+e.ID+"/submit", host.Token, nil)

	// Tayang baru boleh setelah identitasnya disetujui.
	approve := "/admin/experiences/" + e.ID + "/approve"
	assert.Equal(t, "HOST_KYC", call(t, http.StatusConflict, http.MethodPost, approve, admin.Token, nil).code())
	call(t, http.StatusOK, http.MethodPost, "/admin/verifications/"+k.ID+"/approve", admin.Token, nil)
	call(t, http.StatusOK, http.MethodPost, approve, admin.Token, nil)

	// Menambah hosting space belakangan di akun yang sama.
	both := decode[account](t, enable(host.Token, http.StatusOK, "spaces"))
	call(t, http.StatusOK, http.MethodGet, "/provider/spaces", both.Token, nil)
	call(t, http.StatusOK, http.MethodGet, "/host/experiences", both.Token, nil)
	call(t, http.StatusForbidden, http.MethodGet, "/owner/events", both.Token, nil)
}
