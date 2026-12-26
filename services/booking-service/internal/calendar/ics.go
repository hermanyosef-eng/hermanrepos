// Package calendar menulis file iCalendar (RFC 5545) untuk Google Calendar, Apple Calendar, dan Outlook.
package calendar

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Event adalah satu jadwal. UID yang sama dengan Sequence lebih besar memperbarui jadwal yang sudah ada di kalender.
type Event struct {
	UID                            string
	Start, End                     time.Time
	Sequence                       int
	Summary, Location, Description string
}

const stamp = "20060102T150405Z"

// maxLine adalah panjang baris dalam byte, tanpa CRLF.
const maxLine = 75

// Render menulis VCALENDAR berisi events. Waktu ditulis dalam UTC, jadi tidak butuh VTIMEZONE.
func Render(name string, events []Event, now time.Time) []byte {
	var out strings.Builder
	line := func(key, value string) { fold(&out, key+":"+value) }
	utc := func(t time.Time) string { return t.UTC().Format(stamp) }
	line("BEGIN", "VCALENDAR")
	line("VERSION", "2.0")
	line("PRODID", "-//LockinSpace//Booking//EN")
	line("CALSCALE", "GREGORIAN")
	line("METHOD", "PUBLISH")
	line("X-WR-CALNAME", text(name))
	line("REFRESH-INTERVAL;VALUE=DURATION", "PT1H")
	line("X-PUBLISHED-TTL", "PT1H")
	for _, e := range events {
		line("BEGIN", "VEVENT")
		line("UID", text(e.UID))
		line("DTSTAMP", utc(now))
		line("DTSTART", utc(e.Start))
		line("DTEND", utc(e.End))
		line("SEQUENCE", fmt.Sprint(e.Sequence))
		line("STATUS", "CONFIRMED")
		line("SUMMARY", text(e.Summary))
		if e.Location != "" {
			line("LOCATION", text(e.Location))
		}
		if e.Description != "" {
			line("DESCRIPTION", text(e.Description))
		}
		line("END", "VEVENT")
	}
	line("END", "VCALENDAR")
	return []byte(out.String())
}

var escaper = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`)

// text membuang karakter kontrol, supaya judul space tidak bisa menyisipkan baris sendiri, lalu meng-escape tanda baca iCalendar.
func text(s string) string {
	s = strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return escaper.Replace(s)
}

// fold memotong baris panjang tanpa membelah satu karakter. Baris lanjutannya diawali spasi.
func fold(out *strings.Builder, s string) {
	for limit := maxLine; len(s) > limit; limit = maxLine - 1 {
		cut := limit
		for !utf8.RuneStart(s[cut]) {
			cut--
		}
		out.WriteString(s[:cut] + "\r\n ")
		s = s[cut:]
	}
	out.WriteString(s + "\r\n")
}
