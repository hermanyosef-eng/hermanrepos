package document

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/models"
)

func TestPayoutCSVTidakMenjalankanRumus(t *testing.T) {
	note := "=1+1"
	out, err := PayoutCSV([]models.Payout{{OwnerName: "@cmd", BankName: "BCA", Amount: 250000, Currency: "IDR", Status: "PAID", AdminNote: &note,
		CreatedAt: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}}, time.UTC)
	require.NoError(t, err)
	assert.Contains(t, string(out), "2026-12-01 03:00:00,'@cmd,BCA,")
	assert.Contains(t, string(out), ",250000,PAID,,'=1+1")
}
