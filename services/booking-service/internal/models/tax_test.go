package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSaldoPajak(t *testing.T) {
	day := func(m time.Month) time.Time { return time.Date(2027, m, 5, 0, 0, 0, 0, time.UTC) }
	got := Summarize([]TaxEntry{
		{Date: day(1), Currency: "IDR", Amount: 11_000},
		{Date: day(2), Currency: "IDR", Amount: 5_000},
		{Date: day(2), Currency: "IDR", Amount: -11_000},
		{Date: day(2), Currency: "SGD", Amount: 9},
	}, []Remittance{{Currency: "IDR", Period: "2027-01", Amount: 4_000}})
	assert.Equal(t, TaxBalance{Currency: "IDR", Collected: 16_000, Returned: 11_000, Remitted: 4_000, Outstanding: 1_000}, got.Balances[0])
	assert.Equal(t, TaxPeriod{Period: "2027-02", Currency: "IDR", Collected: 5_000, Returned: 11_000}, got.Periods[0])
	assert.Len(t, got.Balances, 2)

	ok := Remittance{Currency: "idr", Period: "2027-01", Amount: 1, PaidOn: "2027-01-01", Reference: " NTPN-1 "}
	assert.Empty(t, ok.Validate(day(1)))
	assert.Equal(t, "IDR", ok.Currency)
	future := ok
	future.PaidOn = "2027-02-01"
	assert.NotEmpty(t, future.Validate(day(1)))
}
