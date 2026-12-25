package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"lockinspace/auth-service/internal/models"
)

func (a *Auth) Balance(ctx context.Context, userID string) (models.Balance, error) {
	return a.users.Balance(ctx, userID)
}

// CreditRefund aman diulang: booking yang sama hanya menambah saldo sekali.
func (a *Auth) CreditRefund(ctx context.Context, in models.RefundInput) (bool, error) {
	return a.users.CreditRefund(ctx, in)
}

// VerifyInternal memeriksa tanda tangan HMAC dari service lain. Kuncinya JWT_SECRET, yang hanya dimiliki backend.
func (a *Auth) VerifyInternal(body []byte, signature string) bool {
	m := hmac.New(sha256.New, []byte(a.cfg.JWTSecret))
	m.Write(body)
	return hmac.Equal([]byte(hex.EncodeToString(m.Sum(nil))), []byte(signature))
}
