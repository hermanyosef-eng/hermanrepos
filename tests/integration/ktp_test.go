//go:build integration

package integration

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Identitas: nomor tidak disimpan polos, akses admin tercatat, dan foto hilang sesudah disetujui.
func TestPerlindunganKTP(t *testing.T) {
	owner, other, admin := register(t, "PROVIDER"), register(t, "PROVIDER"), superadmin(t)
	body := kycBody(t, owner)
	number := body["id_number"].(string)
	k := decode[kyc](t, call(t, http.StatusCreated, http.MethodPost, "/kyc/submit", owner.Token, body))

	taken := kycBody(t, other)
	taken["id_number"] = number
	assert.Equal(t, "KYC_DUPLICATE", call(t, http.StatusConflict, http.MethodPost, "/kyc/submit", other.Token, taken).code())

	conn, err := pgx.Connect(t.Context(), schemaDSN("auth"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	var stored, hash, sealed string
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT id_number, id_number_hash, id_number_encrypted FROM kyc_verifications WHERE id = $1`, k.ID).
		Scan(&stored, &hash, &sealed))
	assert.NotEqual(t, number, stored)
	assert.Len(t, hash, 64)
	assert.NotContains(t, sealed, number)

	file := "/admin/verifications/" + k.ID + "/ktp-file"
	assert.Equal(t, http.StatusForbidden, fileStatus(t, file, owner.Token))
	assert.Equal(t, http.StatusUnauthorized, fileStatus(t, file, ""))
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1"+file, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+admin.Token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "\x89PNG", string(content[:4]), "isi yang dikirim sudah didekripsi")
	assert.Contains(t, res.Header.Get("Cache-Control"), "no-store")
	assert.Equal(t, "nosniff", res.Header.Get("X-Content-Type-Options"))

	call(t, http.StatusOK, http.MethodPost, "/admin/verifications/"+k.ID+"/approve", admin.Token, nil)
	// Sesudah diputuskan, foto menjadi arsip: tidak bisa dibuka admin maupun pemiliknya, tetapi tidak dihapus.
	assert.Equal(t, http.StatusForbidden, fileStatus(t, file, admin.Token))
	assert.Equal(t, http.StatusForbidden, fileStatus(t, k.Document, owner.Token))
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT id_number_encrypted FROM kyc_verifications WHERE id = $1 AND file_deleted_at IS NULL`, k.ID).Scan(&sealed))
	assert.NotEmpty(t, sealed)

	// Hanya superadmin yang membukanya, dengan nomor laporan polisi dan alasan.
	archive := "/admin/verifications/" + k.ID + "/archive-file"
	call(t, http.StatusUnprocessableEntity, http.MethodPost, archive, admin.Token, map[string]string{"case_number": "LP/12/2027"})
	call(t, http.StatusForbidden, http.MethodPost, archive, owner.Token, map[string]string{"case_number": "LP/12/2027", "reason": "Permintaan penyidik"})
	opened, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1"+archive, strings.NewReader(`{"case_number":"LP/12/2027","reason":"Permintaan penyidik Polres"}`))
	require.NoError(t, err)
	opened.Header.Set("Authorization", "Bearer "+admin.Token)
	opened.Header.Set("Content-Type", "application/json")
	found, err := http.DefaultClient.Do(opened)
	require.NoError(t, err)
	defer found.Body.Close()
	assert.Equal(t, http.StatusOK, found.StatusCode)

	rows, err := conn.Query(t.Context(), `SELECT action FROM ktp_access_logs WHERE verification_id = $1 ORDER BY accessed_at, action`, k.ID)
	require.NoError(t, err)
	actions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, []string{"VIEW_KTP", "APPROVE", "VIEW_ARCHIVE"}, actions)
}
