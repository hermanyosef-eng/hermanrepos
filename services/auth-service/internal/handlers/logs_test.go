package handlers

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/services"
)

func TestAdminLogs(t *testing.T) {
	dir := t.TempDir()
	service := ""
	line := func(at, level, msg, extra string) string {
		extra = fmt.Sprintf(`,"service":%q`, service) + extra
		return fmt.Sprintf(`{"time":"2026-12-%sZ","level":%q,"msg":%q%s}`+"\n", at, level, msg, extra)
	}
	write := func(path, content string) {
		path = filepath.Join(dir, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		if strings.HasSuffix(path, ".gz") {
			var buf bytes.Buffer
			z := gzip.NewWriter(&buf)
			_, _ = z.Write([]byte(content))
			require.NoError(t, z.Close())
			content = buf.String()
		}
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
	service = "booking-service"
	write("booking-service.log", line("27T01:00:00", "ERROR", "b1", `,"error":"Deadlock detected","path":"/api/v1/bookings"`)+
		line("27T02:00:00", "WARN", "b2", `,"request_id":"REQ-77"`)+line("27T04:00:00", "ERROR", "b3", "")+"baris rusak\n")
	service = "api-gateway"
	write("api-gateway.log", line("27T03:00:00", "ERROR", "g1", `,"path":"/api/v1/spaces"`)+line("27T05:00:00", "INFO", "g2", ""))
	write("api-gateway-2026-12-26T20-00-00.000.log.gz", line("26T16:30:00", "ERROR", "lama1", "")+line("26T17:30:00", "ERROR", "lama2", ""))
	write("api-gateway-2026-12-25T00-00-00.000.log.gz", line("24T10:00:00", "ERROR", "arsip", ""))
	write("rahasia.log", line("27T09:00:00", "ERROR", "di luar daftar service", ""))

	gin.SetMode(gin.TestMode)
	r := gin.New()
	LogRoutes(r, services.NewLogs(dir), "Asia/Jakarta", secret, openGate)
	do := func(method, query, auth string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/admin/logs"+query, nil)
		req.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	req := func(query string) url.Values {
		v, err := url.ParseQuery(strings.TrimPrefix(query, "?"))
		require.NoError(t, err)
		return v
	}
	admin := bearer(t, superID, models.RoleSuperadmin)
	for query, want := range map[string]string{
		"":                              "b3 g1 b1 lama2 lama1", // bawaan ERROR, terbaru dulu, ditambah arsip terakhir
		"?level=error&limit=2":          "b3 g1",
		"?level=WARN":                   "b2",
		"?level=INFO":                   "g2",
		"?level=ALL&limit=9999":         "g2 b3 g1 b2 b1 lama2 lama1",
		"?q=deadlock":                   "b1",
		"?q=/API/v1/spaces":             "g1",
		"?q=req-77":                     "", // cocok, tapi levelnya WARN
		"?level=ALL&q=req-77":           "b2",
		"?date=2026-12-27":              "b3 g1 b1 lama2", // hari di Jakarta: 26 Des 17.00 sampai 27 Des 17.00 UTC
		"?date=2026-12-24":              "arsip",
		"?date=2026-12-20":              "",
		"?file=../../x":                 "b3 g1 b1 lama2 lama1", // parameter lain diabaikan
		"?service=all":                  "b3 g1 b1 lama2 lama1",
		"?service=booking-service":      "b3 b1",
		"?service=api-gateway&level=ALL": "g2 g1 lama2 lama1",
		"?service=space-service":        "", // belum punya file
	} {
		w := do(http.MethodGet, query, admin)
		require.Equal(t, http.StatusOK, w.Code, query)
		var body struct {
			Data []struct{ Msg, Service string }
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), query)
		var got []string
		for _, e := range body.Data {
			got = append(got, e.Msg)
			if want := req(query).Get("service"); want != "" && want != "all" {
				assert.Equal(t, want, e.Service, query)
			}
			assert.NotEmpty(t, e.Service)
		}
		assert.Equal(t, want, strings.Join(got, " "), query)
	}
	assert.Contains(t, do(http.MethodGet, "?q=tidakada", admin).Body.String(), `"data":[]`)
	for _, q := range []string{"?level=FATAL", "?service=rahasia", "?service=../auth-service", "?service=payment-mock-service", "?date=../../etc/passwd", "?date=27-12-2026", "?limit=0", "?limit=x", "?q=" + strings.Repeat("a", 101)} {
		assert.Equal(t, http.StatusBadRequest, do(http.MethodGet, q, admin).Code, q)
	}

	coAdmin := bearer(t, coID, models.RoleCoAdmin)
	assert.Equal(t, http.StatusOK, do(http.MethodGet, "", coAdmin).Code)
	methods := []string{http.MethodDelete, http.MethodPut, http.MethodPatch, http.MethodPost}
	for _, m := range methods {
		w := do(m, "", admin)
		assert.Equal(t, http.StatusMethodNotAllowed, w.Code, m)
		assert.Equal(t, http.MethodGet, w.Header().Get("Allow"))
	}
	for _, auth := range []string{"", "Bearer rusak", bearer(t, custID, models.RoleCustomer), bearer(t, custID, models.RoleSpaceowner)} {
		for _, m := range append(methods, http.MethodGet) {
			assert.Equal(t, http.StatusNotFound, do(m, "", auth).Code, m)
		}
	}
	_, err := os.Stat(filepath.Join(dir, "booking-service.log"))
	assert.NoError(t, err)
}
