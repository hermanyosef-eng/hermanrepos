package models

import (
	"testing"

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
