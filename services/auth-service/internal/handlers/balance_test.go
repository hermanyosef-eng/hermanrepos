package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/services"
)

// wallet mencatat refund yang lolos pemeriksaan handler.
type wallet struct {
	services.Store
	got []models.RefundInput
}

func (w *wallet) CreditRefund(_ context.Context, in models.RefundInput) (bool, error) {
	if in.UserID != custID {
		return false, repository.ErrNotFound
	}
	w.got = append(w.got, in)
	return true, nil
}

func (w *wallet) Balance(_ context.Context, id string) (models.Balance, error) {
	b := models.Balance{Balances: []models.CurrencyBalance{}, Transactions: []models.BalanceTransaction{}}
	for _, in := range w.got {
		if in.UserID == id {
			b.Balances = append(b.Balances, models.CurrencyBalance{Currency: in.Currency, Balance: in.Amount})
		}
	}
	return b, nil
}

func TestSaldoDanRefundInternal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &wallet{}
	auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil, nil)
	require.NoError(t, err)
	r := gin.New()
	Routes(r, auth, secret, "http://app")

	do := func(method, path, body, header, value string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set(header, value)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	sign := func(body string) string {
		m := hmac.New(sha256.New, []byte(secret))
		m.Write([]byte(body))
		return hex.EncodeToString(m.Sum(nil))
	}
	refund := `{"user_id":"` + custID + `","booking_id":"b1","amount":160000,"currency":"AUD","description":"Ruang"}`
	for name, tc := range map[string]struct {
		body, signature string
		want            int
	}{
		"tanpa tanda tangan":                {refund, "", http.StatusUnauthorized},
		"isi diubah setelah ditandatangani": {strings.Replace(refund, "160000", "960000", 1), sign(refund), http.StatusUnauthorized},
		"nominal negatif":                   {strings.Replace(refund, "160000", "-1", 1), sign(strings.Replace(refund, "160000", "-1", 1)), http.StatusBadRequest},
		"mata uang asing":                  {strings.Replace(refund, "AUD", "XXX", 1), sign(strings.Replace(refund, "AUD", "XXX", 1)), http.StatusBadRequest},
		"user tidak ada":                    {strings.Replace(refund, custID, "x", 1), sign(strings.Replace(refund, custID, "x", 1)), http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, do(http.MethodPost, "/internal/refunds", tc.body, SignatureHeader, tc.signature).Code)
		})
	}
	assert.Empty(t, store.got)
	assert.Equal(t, http.StatusOK, do(http.MethodPost, "/internal/refunds", refund, SignatureHeader, sign(refund)).Code)

	const path = "/api/v1/users/me/balance"
	assert.Equal(t, http.StatusUnauthorized, do(http.MethodGet, path, "", "X", "").Code)
	assert.Contains(t, do(http.MethodGet, path, "", "Authorization", bearer(t, custID, models.RoleCustomer)).Body.String(), `"balances":[{"currency":"AUD","balance":160000}]`)
	assert.Contains(t, do(http.MethodGet, path, "", "Authorization", bearer(t, coID, models.RoleCoAdmin)).Body.String(), `"balances":[]`, "saldo orang lain tidak terlihat")
}
