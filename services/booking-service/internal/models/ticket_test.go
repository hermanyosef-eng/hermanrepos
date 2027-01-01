package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPesananTiket(t *testing.T) {
	sale := TicketSale{TicketType: TicketType{Price: 50_000}, OrganizerRole: RoleSpaceowner, Currency: "IDR", CommissionPct: 20}
	o := NewTicketOrder(sale, "u", 2, MethodQRIS)
	assert.Equal(t, []int64{100_000, 20_000, 80_000}, []int64{o.Total, o.Commission, o.Net})
	sale.OrganizerRole = RoleSuperadmin
	assert.Zero(t, NewTicketOrder(sale, "u", 1, MethodQRIS).Net)
	sale.Price = 0
	assert.Empty(t, NewTicketOrder(sale, "u", 1, MethodQRIS).Method)
}

func TestHariBerlakuTiket(t *testing.T) {
	start, end := time.Date(2027, 2, 5, 3, 0, 0, 0, time.UTC), time.Date(2027, 2, 7, 15, 0, 0, 0, time.UTC)
	at := func(day int, hour int) time.Time { return time.Date(2027, 2, day, hour, 0, 0, 0, time.UTC) }
	ok := func(now time.Time, day string) bool { _, v := TicketDay(now, start, end, "Asia/Jakarta", day); return v }
	assert.True(t, ok(at(4, 18), ""), "sudah tanggal 5 di Jakarta")
	assert.False(t, ok(at(4, 10), ""))
	assert.True(t, ok(at(6, 3), "2027-02-06"))
	assert.False(t, ok(at(5, 3), "2027-02-06"))
	assert.False(t, ok(at(8, 3), ""))
}
