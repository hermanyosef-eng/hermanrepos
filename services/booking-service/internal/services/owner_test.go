package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"lockinspace/booking-service/internal/models"
)

func TestPayoutDitahanSampaiIdentitasTerverifikasi(t *testing.T) {
	f := models.Finance{Totals: []models.Totals{{Currency: "IDR", TotalRevenue: 300, PendingPayout: 100, TotalRefunded: 50}, {Currency: "AUD", TotalRevenue: 90}}, Transactions: []models.Transaction{
		{PayoutStatus: models.PayoutReady}, {PayoutStatus: models.PayoutHeld}, {PayoutStatus: models.PayoutRefunded},
	}}
	holdPayouts(&f)
	assert.Equal(t, int64(300), f.Totals[0].PendingPayout)
	assert.Equal(t, int64(90), f.Totals[1].PendingPayout)
	var got []string
	for _, x := range f.Transactions {
		got = append(got, x.PayoutStatus)
	}
	assert.Equal(t, []string{models.PayoutHeld, models.PayoutHeld, models.PayoutRefunded}, got)
}
