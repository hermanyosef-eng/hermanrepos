//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ticketOrder struct {
	Status string   `json:"status"`
	Total  int64    `json:"total"`
	URL    string   `json:"payment_url"`
	Codes  []string `json:"codes"`
}

type withTickets struct {
	Tickets []struct {
		ID   string
		Sold int
	} `json:"tickets"`
	Slug string `json:"slug"`
}

func TestTiketEvent(t *testing.T) {
	admin := superadmin(t)
	buyer, other := register(t, "RENTER"), register(t, "RENTER")
	day := time.Now().AddDate(0, 1, 0).Format("2006-01-02")
	e := decode[withTickets](t, call(t, http.StatusCreated, http.MethodPost, "/admin/events", admin.Token, map[string]any{
		"title": "Konser Tiket", "description": strings.Repeat("Konser dengan tiket. ", 3), "city": "Jakarta", "venue": "Gedung Serbaguna",
		"start": day + "T19:00", "end": day + "T21:00",
		"tickets": []map[string]any{{"name": "Reguler", "price": 50_000, "quota": 6}, {"name": "Gratis", "price": 0, "quota": 2}},
	}))
	require.Len(t, e.Tickets, 2)
	paid, free := "/admissions/"+e.Tickets[0].ID+"/buy", "/admissions/"+e.Tickets[1].ID+"/buy"
	buy := func(status int, who account, path string, n int) envelope {
		return call(t, status, http.MethodPost, path, who.Token, map[string]any{"quantity": n, "payment_method": "qris"})
	}

	o := decode[ticketOrder](t, buy(http.StatusCreated, buyer, paid, 2))
	assert.Equal(t, int64(100_000), o.Total, "tanpa biaya admin")
	assert.Equal(t, "PENDING", o.Status)
	assert.Empty(t, o.Codes)
	pay(t, o.URL, "success")
	mine := get[[]ticketOrder](t, "/admissions/mine", buyer.Token)
	require.Len(t, mine, 1)
	assert.Len(t, mine[0].Codes, 2)

	assert.Equal(t, "TICKET_LIMIT", buy(422, buyer, paid, 4).code())
	assert.Equal(t, "SOLD_OUT", buy(409, other, paid, 5).code(), "tersisa 4")

	rsvp := decode[ticketOrder](t, buy(http.StatusCreated, other, free, 2))
	assert.Equal(t, "PAID", rsvp.Status)
	assert.Len(t, rsvp.Codes, 2)
	assert.Equal(t, "SOLD_OUT", buy(409, buyer, free, 1).code())

	// Belum masuk periode penjualan, dan tiket per tanggal.
	later := decode[withTickets](t, call(t, http.StatusCreated, http.MethodPost, "/admin/events", admin.Token, map[string]any{
		"title": "Festival Nanti", "description": strings.Repeat("Festival tiga hari. ", 3), "city": "Jakarta", "venue": "Gedung Serbaguna",
		"start": day + "T10:00", "end": time.Now().AddDate(0, 1, 2).Format("2006-01-02") + "T22:00", "sales_start": day + "T09:00",
		"tickets": []map[string]any{{"name": "Hari 1", "price": 0, "quota": 5, "day": day}},
	}))
	assert.Equal(t, "SOLD_OUT", buy(409, buyer, "/admissions/"+later.Tickets[0].ID+"/buy", 1).code())

	// Pembayaran gagal mengembalikan kuota.
	failed := decode[ticketOrder](t, buy(http.StatusCreated, other, paid, 3))
	pay(t, failed.URL, "failure")
	assert.Equal(t, 2, get[withTickets](t, "/events/"+e.Slug, "").Tickets[0].Sold)
}
