//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type complaintRow struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Role      string   `json:"role"`
	Evidence  []string `json:"evidence"`
	Proposed  int64    `json:"proposed_amount"`
	Amount    int64    `json:"amount"`
	MaxAmount int64    `json:"max_amount"`
}

// fileComplaint mengirim komplain multipart; files berisi nama field lalu isinya.
func fileComplaint(t *testing.T, token, bookingID string, amount int64, files ...[2]string) (int, envelope) {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	require.NoError(t, w.WriteField("reason", "AC mati sepanjang sesi rekaman"))
	require.NoError(t, w.WriteField("amount", strconv.FormatInt(amount, 10)))
	for _, f := range files {
		part, err := w.CreateFormFile(f[0], "bukti")
		require.NoError(t, err)
		_, err = part.Write([]byte(f[1]))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	req, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1/bookings/"+bookingID+"/complaint", &body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	var e envelope
	require.NoError(t, json.Unmarshal(raw, &e), string(raw))
	return res.StatusCode, e
}

func TestKomplain(t *testing.T) {
	owner, customer, stranger, admin := verifiedOwner(t), register(t, "RENTER"), register(t, "RENTER"), superadmin(t)
	s := newSpace(t, owner, 0)
	booking := confirmedBooking(t, customer, s, 9, 13)
	photo := [2]string{"photos", "\x89PNG\r\n\x1a\nbukti"}
	video := [2]string{"video", "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"}

	status, _ := fileComplaint(t, customer.Token, booking, 1000, photo, video)
	assert.Equal(t, http.StatusConflict, status, "sesi belum berlangsung")
	bookingSQL(t, `UPDATE bookings SET start_time = now() - interval '1 day 4 hours', end_time = now() - interval '1 day' WHERE id = $1`, booking)
	call(t, http.StatusCreated, http.MethodPost, "/bank-accounts/link", owner.Token, map[string]string{"bank_code": "BCA", "account_number": "1234567890"})
	assert.Zero(t, available(t, owner), "baru cair 3 hari setelah sesi")

	status, _ = fileComplaint(t, customer.Token, booking, 1000, photo)
	assert.Equal(t, http.StatusUnprocessableEntity, status, "video wajib")
	status, _ = fileComplaint(t, customer.Token, booking, 1000, photo, [2]string{"video", photo[1]})
	assert.Equal(t, http.StatusUnprocessableEntity, status, "isi file diperiksa")
	status, _ = fileComplaint(t, stranger.Token, booking, 1000, photo, video)
	assert.Equal(t, http.StatusConflict, status, "bukan booking-nya")
	status, _ = fileComplaint(t, customer.Token, booking, share(4)+1, photo, video)
	assert.Equal(t, http.StatusUnprocessableEntity, status, "melebihi nilai sewa")
	status, e := fileComplaint(t, customer.Token, booking, 50000, photo, video)
	require.Equal(t, http.StatusCreated, status, e.Message)
	status, _ = fileComplaint(t, customer.Token, booking, 50000, photo, video)
	assert.Equal(t, http.StatusConflict, status, "satu komplain per booking")

	// Dana ditahan walaupun 3 hari sudah lewat.
	finish(t, booking)
	assert.Zero(t, available(t, owner))

	c := get[[]complaintRow](t, "/complaints", owner.Token)[0]
	assert.Equal(t, "owner", c.Role)
	require.Len(t, c.Evidence, 2)
	assert.Empty(t, get[[]complaintRow](t, "/complaints", stranger.Token))
	file := "/complaints/" + c.ID + "/evidence/" + c.Evidence[0]
	call(t, http.StatusUnauthorized, http.MethodGet, file, "", nil)
	call(t, http.StatusNotFound, http.MethodGet, file, stranger.Token, nil)
	assert.NotEmpty(t, download(t, http.StatusOK, file, owner.Token))

	respond := "/complaints/" + c.ID + "/respond"
	call(t, http.StatusConflict, http.MethodPost, respond, customer.Token, map[string]any{"action": "ACCEPT"})
	call(t, http.StatusNotFound, http.MethodPost, respond, stranger.Token, map[string]any{"action": "ACCEPT"})
	call(t, http.StatusOK, http.MethodPost, respond, owner.Token, map[string]any{"action": "COUNTER", "amount": 30000})
	decide := "/admin/complaints/" + c.ID
	call(t, http.StatusConflict, http.MethodPatch, decide, admin.Token, map[string]any{"amount": 30000, "admin_note": "x"})
	call(t, http.StatusOK, http.MethodPost, respond, customer.Token, map[string]any{"action": "ACCEPT"})
	call(t, http.StatusForbidden, http.MethodPatch, decide, owner.Token, map[string]any{"amount": 30000})
	call(t, http.StatusOK, http.MethodPatch, decide, admin.Token, map[string]any{"amount": 30000})
	call(t, http.StatusConflict, http.MethodPatch, decide, admin.Token, map[string]any{"amount": 30000})

	done := get[[]complaintRow](t, "/complaints", customer.Token)[0]
	assert.Equal(t, "RESOLVED", done.Status)
	assert.EqualValues(t, 30000, done.Amount)
	assert.Equal(t, share(4), done.MaxAmount)
	assert.Equal(t, share(4)-30000, available(t, owner), "sisanya cair ke spaceowner")

}
