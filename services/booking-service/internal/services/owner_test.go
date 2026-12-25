package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"lockinspace/booking-service/internal/models"
)

func TestPayoutDitahanSampaiIdentitasTerverifikasi(t *testing.T) {
	f := models.Finance{TotalRevenue: 300, PendingPayout: 100, TotalRefunded: 50, Transactions: []models.Transaction{
		{PayoutStatus: models.PayoutReady}, {PayoutStatus: models.PayoutHeld}, {PayoutStatus: models.PayoutRefunded},
	}}
	holdPayouts(&f)
	assert.Equal(t, int64(300), f.PendingPayout)
	var got []string
	for _, x := range f.Transactions {
		got = append(got, x.PayoutStatus)
	}
	assert.Equal(t, []string{models.PayoutHeld, models.PayoutHeld, models.PayoutRefunded}, got)
}
