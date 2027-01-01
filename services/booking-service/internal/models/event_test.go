package models

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEventInput(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	ok := EventInput{Title: "Malam Akustik", Description: strings.Repeat("a", 30), City: "Bandung", Venue: "Jl. Dago 10", Start: "2027-01-10T19:00", End: "2027-01-10T22:00", Video: "https://youtu.be/aqz-KE-bpKQ?t=3"}
	e, errs := ok.Build("Asia/Jakarta", now)
	assert.Empty(t, errs)
	assert.Equal(t, "aqz-KE-bpKQ", e.Youtube)
	assert.Equal(t, 12, e.StartTime.UTC().Hour())
	e.Localize()
	assert.Equal(t, "2027-01-10T19:00", e.Start)

	bad := ok
	bad.Title, bad.End, bad.Video = "ab", bad.Start, "https://evil.test/aqz-KE-bpKQ"
	_, errs = bad.Build("Asia/Jakarta", now)
	assert.Equal(t, []string{"Judul event 5 sampai 120 karakter", "Jadwal event tidak valid", "Link video harus dari YouTube"}, errs)
	assert.Equal(t, "malam-akustik-x1", EventSlug("Malam  Akustik!", "x1"))
	assert.Equal(t, "event-x1", EventSlug("音楽", "x1"))
}

func TestPeriodeJualDanTiketPerTanggal(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	in := EventInput{Title: "Festival Tiga Hari", Description: "Festival musik selama tiga hari.", City: "Bandung", Venue: "Lapangan Gasibu",
		Start: "2027-02-05T10:00", End: "2027-02-07T22:00", SalesStart: "2027-01-10T09:00", SalesEnd: "2027-02-04T23:00",
		Tickets: []TicketInput{{Name: "Hari 2", Price: 1, Quota: 1, Day: "2027-02-06"}, {Name: "Terusan", Price: 2, Quota: 1}}}
	e, errs := in.Build("Asia/Jakarta", now)
	assert.Empty(t, errs)
	e.Localize()
	assert.Equal(t, "2027-01-10T09:00", e.SalesStart)

	in.Tickets[0].Day = "2027-02-08"
	_, errs = in.Build("Asia/Jakarta", now)
	assert.Contains(t, errs, "Data tiket tidak valid")

	in.Tickets, in.SalesEnd = nil, "2027-01-01T00:00"
	_, errs = in.Build("Asia/Jakarta", now)
	assert.Contains(t, errs, "Periode penjualan tiket tidak valid")
}
