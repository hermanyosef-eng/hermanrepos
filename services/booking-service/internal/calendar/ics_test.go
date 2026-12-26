package calendar

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestRender(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	start := time.Date(2026, 12, 29, 10, 0, 0, 0, wib)
	title := "Studio A, Lantai 2; \\ \r\nEND:VCALENDAR " + strings.Repeat("音楽", 30)
	out := string(Render("Studio", []Event{{UID: "b1@lockinspace", Start: start, End: start.Add(2 * time.Hour), Sequence: 2, Summary: title,
		Location: "Jl. Uji 1, Bandung", Description: "INV-1\nhttp://app/my-bookings"}}, start))

	assert.True(t, strings.HasPrefix(out, "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n"))
	assert.True(t, strings.HasSuffix(out, "END:VEVENT\r\nEND:VCALENDAR\r\n"))
	assert.NotContains(t, strings.ReplaceAll(out, "\r\n", ""), "\n", "semua baris berakhir CRLF")
	lines := strings.Split(strings.TrimSuffix(out, "\r\n"), "\r\n")
	ends := 0
	for _, l := range lines {
		assert.LessOrEqual(t, len(l), 75)
		assert.True(t, utf8.ValidString(l), "huruf tidak terbelah")
		if l == "END:VCALENDAR" {
			ends++
		}
	}
	assert.Equal(t, 1, ends, "judul space tidak bisa menutup kalender lebih awal")
	flat := strings.ReplaceAll(out, "\r\n ", "")
	for _, want := range []string{"DTSTART:20261229T030000Z", "DTEND:20261229T050000Z", "SEQUENCE:2", "UID:b1@lockinspace", "LOCATION:Jl. Uji 1\\, Bandung",
		`SUMMARY:Studio A\, Lantai 2\; \\ \nEND:VCALENDAR 音楽`, `DESCRIPTION:INV-1\nhttp://app/my-bookings`} {
		assert.Contains(t, flat, want)
	}
	assert.Contains(t, string(Render("Kosong", nil, start)), "BEGIN:VCALENDAR")
}
