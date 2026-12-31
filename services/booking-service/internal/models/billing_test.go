package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBilling(t *testing.T) {
	ok := Billing{CompanyName: " PT Contoh ", TaxID: "01.234.567.8-901.000"}
	assert.Empty(t, ok.Normalize())
	assert.Equal(t, "PT Contoh", ok.CompanyName)
	assert.Empty(t, (&Billing{}).Normalize(), "semua kosong berarti dihapus")
	assert.NotEmpty(t, (&Billing{TaxID: "0123456789"}).Normalize(), "tanpa nama")
	assert.NotEmpty(t, (&Billing{CompanyName: "PT", TaxID: "<script>"}).Normalize())

	now := time.Now()
	b := Booking{PaidAt: &now, Status: StatusCompleted, EndTime: now.AddDate(0, 0, -6)}
	assert.True(t, b.CanBill(now))
	b.EndTime = now.AddDate(0, 0, -8)
	assert.False(t, b.CanBill(now))
}
