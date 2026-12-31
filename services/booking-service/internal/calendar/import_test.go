package calendar

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	ics := strings.ReplaceAll(`BEGIN:VCALENDAR
BEGIN:VEVENT
UID:utc
DTSTART:20270105T020000Z
DTEND:20270105T040000Z
BEGIN:VALARM
DURATION:PT15M
END:VALARM
END:VEVENT
BEGIN:VEVENT
UID:mingguan
DTSTART;TZID=Asia/Jakarta:20261201T130000
DURATION:PT1H30M
RRULE:FREQ=WEEKLY;BYDAY=TU
EXDATE;TZID=Asia/Jakarta:20270112T130000
END:VEVENT
BEGIN:VEVENT
UID:mingguan
RECURRENCE-ID;TZID=Asia/Jakarta:20270119T130000
DTSTART;TZID=Asia/Jakarta:20270120T090000
DTEND;TZID=Asia/Jakarta:20270120T100000
END:VEVENT
BEGIN:VEVENT
UID:libur
DTSTART;VALUE=DATE:20270108
END:VEVENT
BEGIN:VEVENT
UID:batal
STATUS:CANCELLED
DTSTART:20270106T020000Z
DTEND:20270106T040000Z
END:VEVENT
BEGIN:VEVENT
UID:abc@lockinspace
DTSTART:20270106T020000Z
DTEND:20270106T040000Z
END:VEVENT
END:VCALENDAR`, "\n", "\r\n")
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, jakarta)
	got, err := Parse(strings.NewReader(ics), jakarta, from, from.AddDate(0, 0, 26))
	require.NoError(t, err)
	var list []string
	for _, b := range got {
		list = append(list, b.UID+" "+b.Start.In(jakarta).Format("02 15:04")+"-"+b.End.In(jakarta).Format("02 15:04"))
	}
	assert.ElementsMatch(t, []string{
		"utc 05 09:00-05 11:00",
		"mingguan 05 13:00-05 14:30", "mingguan 26 13:00-26 14:30",
		"mingguan 20 09:00-20 10:00",
		"libur 08 00:00-09 00:00",
	}, list)
	_, err = Parse(strings.NewReader("<html>"), jakarta, from, from.AddDate(0, 0, 1))
	assert.ErrorIs(t, err, ErrFormat)
}

func TestAlamatKalender(t *testing.T) {
	got, err := CleanURL("webcal://calendar.example.com/a.ics")
	require.NoError(t, err)
	assert.Equal(t, "https://calendar.example.com/a.ics", got)
	for _, bad := range []string{
		"http://example.com/a.ics", "https://localhost/a", "https://127.0.0.1/a", "https://10.0.0.5/a", "https://169.254.169.254/meta",
		"https://[::1]/a", "https://[::ffff:192.168.1.1]/a", "https://user:pw@example.com/a", "https://example.com:8080/a", "file:///etc/passwd",
	} {
		_, err := CleanURL(bad)
		assert.ErrorIs(t, err, ErrURL, bad)
	}
	// Nama yang menunjuk ke jaringan dalam ditolak saat menyambung.
	_, err = Fetch(context.Background(), "https://localtest.me/a.ics")
	assert.ErrorIs(t, err, ErrURL)
}
