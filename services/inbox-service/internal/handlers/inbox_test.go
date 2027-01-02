package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/services"
)

// Store sengaja nil: request yang lolos penjaga role akan panic (500), yang ditahan mendapat 401, 403, atau 422.
func TestInboxDijagaRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) { c.AbortWithStatus(http.StatusTeapot) }))
	InboxRoutes(r, services.NewInbox(nil, nil, nil, nil, nil), secret, openGate)
	const passed = http.StatusTeapot

	call := func(method, path, auth, body string) int {
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	ticket := `{"subject":"Refund belum masuk","category":"refund","body":"Halo"}`
	start := `{"space_id":"` + superID + `"}`
	for _, tc := range []struct {
		method, path, body                 string
		customer, owner, coAdmin, superadm int
	}{
		{"GET", "/admin/tickets", "", 403, 403, passed, passed},
		{"PATCH", "/admin/tickets/" + superID + "/status", `{"status":"CLOSED"}`, 403, 403, passed, passed},
		{"GET", "/tickets/me", "", passed, passed, 403, 403},
		{"POST", "/conversations", start, passed, 403, 403, 403},
		{"GET", "/conversations", "", passed, passed, passed, passed},
		{"GET", "/notifications", "", passed, passed, passed, passed},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			for role, want := range map[string]int{models.RoleCustomer: tc.customer, models.RoleSpaceowner: tc.owner,
				models.RoleCoAdmin: tc.coAdmin, models.RoleSuperadmin: tc.superadm} {
				assert.Equal(t, want, call(tc.method, tc.path, bearer(t, custID, role), tc.body), role)
			}
			assert.Equal(t, http.StatusUnauthorized, call(tc.method, tc.path, "", tc.body))
		})
	}
	assert.Equal(t, http.StatusForbidden, call("POST", "/tickets", bearer(t, superID, models.RoleCoAdmin), ticket), "admin menjawab tiket, bukan membuatnya")
	assert.Equal(t, http.StatusUnauthorized, call("POST", "/tickets", "Bearer rusak", ticket), "sesi habis tidak dianggap tamu")
	admin := bearer(t, superID, models.RoleSuperadmin)
	assert.Equal(t, 422, call("PATCH", "/admin/tickets/"+superID+"/status", admin, `{"status":"SELESAI"}`))
	assert.Equal(t, 400, call("GET", "/admin/tickets?status=SELESAI", admin, ""))
	assert.Equal(t, 404, call("GET", "/tickets/bukan-uuid", admin, ""))
	assert.Equal(t, 422, call("POST", "/conversations/"+superID+"/messages", admin, `{"body":"  "}`))
}

// ticketStore menyimpan tiket terakhir. Method lain memanggil InboxStore yang nil, jadi langsung panic.
type ticketStore struct {
	services.InboxStore
	saved models.TicketInput
}

func (s *ticketStore) CreateTicket(_ context.Context, userID, role string, in models.TicketInput) (models.Ticket, error) {
	s.saved = in
	t := models.Ticket{ID: superID, Subject: in.Subject, UserRole: role, IsGuest: userID == ""}
	if userID != "" {
		t.UserID = &userID
		return t, nil
	}
	t.GuestName, t.GuestEmail, t.GuestPhone = &in.GuestName, &in.GuestEmail, &in.GuestPhone
	return t, nil
}

type silentBus struct{}

func (silentBus) Publish(context.Context, string, any) error { return nil }

func TestBuatTiket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const issue = `"subject":"Tidak bisa daftar","category":"account","body":"Halo"`
	for name, tc := range map[string]struct {
		auth, body string
		status     int
		details    []string
	}{
		"tamu tanpa email dan telepon": {"", `{"guest_name":"Sari",` + issue + `}`, 400,
			[]string{"Format email tidak valid", "Nomor telepon harus 7 sampai 20 karakter, contoh 0812 3456 7890"}},
		"tamu tanpa telepon":         {"", `{"guest_name":"Sari","guest_email":"sari@mail.com",` + issue + `}`, 400, nil},
		"tamu tanpa nama":            {"", `{"guest_email":"sari@mail.com","guest_phone":"0812 3456 7890",` + issue + `}`, 400, nil},
		"tamu dengan email rusak":    {"", `{"guest_name":"Sari","guest_email":"sari@","guest_phone":"0812 3456 7890",` + issue + `}`, 400, nil},
		"tamu dengan kontak lengkap": {"", `{"guest_name":" Sari  Dewi ","guest_email":"Sari@Mail.com","guest_phone":"0812 3456 7890",` + issue + `}`, 201, nil},
		"tamu tanpa isi pesan":       {"", `{"guest_name":"Sari","guest_email":"sari@mail.com","guest_phone":"0812 3456 7890"}`, 422, nil},
		"user login tanpa kontak":    {bearer(t, custID, models.RoleCustomer), `{` + issue + `}`, 201, nil},
		"kontak dari user login diabaikan": {bearer(t, custID, models.RoleSpaceowner),
			`{"guest_name":"Orang Lain","guest_email":"lain@mail.com","guest_phone":"0812 3456 7890",` + issue + `}`, 201, nil},
	} {
		t.Run(name, func(t *testing.T) {
			store := &ticketStore{}
			r := gin.New()
			InboxRoutes(r, services.NewInbox(store, nil, silentBus{}, nil, nil), secret, openGate)
			req := httptest.NewRequest("POST", "/api/v1/tickets", strings.NewReader(tc.body))
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code, w.Body.String())

			var out struct {
				Data  models.Ticket `json:"data"`
				Error struct {
					Details []string `json:"details"`
				} `json:"error"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
			if tc.details != nil {
				assert.Equal(t, tc.details, out.Error.Details)
			}
			if tc.status != http.StatusCreated {
				assert.Empty(t, store.saved, "tidak ada yang disimpan")
				return
			}
			if guest := tc.auth == ""; guest {
				assert.True(t, out.Data.IsGuest)
				assert.Nil(t, out.Data.UserID)
				assert.Equal(t, "Sari Dewi", *out.Data.GuestName)
				assert.Equal(t, "sari@mail.com", *out.Data.GuestEmail)
			} else {
				assert.False(t, out.Data.IsGuest)
				require.NotNil(t, out.Data.UserID)
				assert.Equal(t, custID, *out.Data.UserID)
				assert.Empty(t, store.saved.GuestEmail)
			}
		})
	}
}

const (
	secret  = "secret-khusus-unit-test-32-karakter"
	superID = "00000000-0000-4000-8000-0000000000a1"
	coID    = "00000000-0000-4000-8000-0000000000a2"
	custID  = "00000000-0000-4000-8000-0000000000a3"
)

func openGate(context.Context, string) (string, error) { return "", nil }

func bearer(t *testing.T, id, role string) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": id, "role": role, "typ": "access", "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	require.NoError(t, err)
	return "Bearer " + s
}
