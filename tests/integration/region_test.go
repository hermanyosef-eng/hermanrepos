//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKonfigurasiPublik(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("..", "..", "frontend", "tests", "fixtures", "region-global.json"))
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(get[json.RawMessage](t, "/config/public", "")), "tanpa login, lewat api-gateway")
}

func TestBankMengikutiNegaraAkun(t *testing.T) {
	type bank struct{ Code string }
	codes := func(country string) (out []string) {
		for _, b := range get[[]bank](t, "/banks?country="+country, "") {
			out = append(out, b.Code)
		}
		return out
	}
	assert.Contains(t, codes("ID"), "BCA")
	assert.Contains(t, codes("AU"), "AU_CBA")
	assert.NotContains(t, codes("AU"), "BCA")
	assert.Contains(t, codes("JP"), "JP_MUFG")
	call(t, http.StatusBadRequest, http.MethodGet, "/banks?country=US", "", nil)

	owner := registerIn(t, "PROVIDER", "AU")
	link := func(want int, code, number string) envelope {
		return call(t, want, http.MethodPost, "/bank-accounts/link", owner.Token, map[string]string{"bank_code": code, "account_number": number})
	}
	assert.Equal(t, "BANK_UNKNOWN", link(http.StatusUnprocessableEntity, "BCA", "1234567890").code())
	link(http.StatusCreated, "AU_CBA", "062000 12345678")
}

// Selama pembayaran masih simulasi, tidak ada webhook pembayaran yang terbuka untuk internet.
func TestWebhookPublikTertutupSaatSimulasi(t *testing.T) {
	res, err := http.Post(gatewayURL+"/api/v1/payments/webhook", "application/json", strings.NewReader(`{"status":"PAID"}`))
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}
