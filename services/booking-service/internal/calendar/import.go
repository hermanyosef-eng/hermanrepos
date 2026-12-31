package calendar

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// Busy adalah satu rentang sibuk dari kalender luar.
type Busy struct {
	UID        string
	Start, End time.Time
}

var ErrFormat = errors.New("bukan berkas iCalendar")

const (
	maxBusy  = 2000
	maxSteps = 50_000 // perulangan lama atau sangat rapat tidak boleh menghabiskan CPU
)

type vevent struct {
	uid, rule     string
	start, end    time.Time
	recurrence    time.Time
	exdates       []time.Time
	length        time.Duration
	allDay, ignore bool
}

// Parse membaca jadwal sibuk yang beririsan dengan [from, to). loc dipakai untuk waktu tanpa zona dan acara sehari penuh.
func Parse(r io.Reader, loc *time.Location, from, to time.Time) ([]Busy, error) {
	lines, err := unfold(r)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 || !strings.EqualFold(strings.TrimPrefix(lines[0], "\ufeff"), "BEGIN:VCALENDAR") {
		return nil, ErrFormat
	}
	var events []vevent
	var e *vevent
	depth := 0 // VALARM di dalam VEVENT punya DURATION sendiri
	for _, l := range lines {
		name, params, value := split(l)
		switch {
		case name == "BEGIN" && value == "VEVENT":
			e, depth = &vevent{}, 0
		case e == nil:
		case name == "BEGIN":
			depth++
		case name == "END" && value != "VEVENT":
			depth--
		case name == "END":
			if !e.start.IsZero() {
				events = append(events, *e)
			}
			e = nil
		case depth > 0:
		case name == "UID":
			e.uid = value
		case name == "DTSTART":
			e.start, e.allDay = moment(value, params, loc)
		case name == "DTEND":
			e.end, _ = moment(value, params, loc)
		case name == "DURATION":
			e.length = duration(value)
		case name == "RRULE":
			e.rule = value
		case name == "EXDATE":
			for _, v := range strings.Split(value, ",") {
				if t, _ := moment(v, params, loc); !t.IsZero() {
					e.exdates = append(e.exdates, t)
				}
			}
		case name == "RECURRENCE-ID":
			e.recurrence, _ = moment(value, params, loc)
		case (name == "STATUS" && value == "CANCELLED") || (name == "TRANSP" && value == "TRANSPARENT"):
			e.ignore = true
		}
	}

	// Kejadian yang diubah satu per satu menggantikan kejadian asli di perulangannya.
	moved := map[string]bool{}
	for _, e := range events {
		if !e.recurrence.IsZero() {
			moved[e.uid+e.recurrence.UTC().String()] = true
		}
	}
	var out []Busy
	for _, e := range events {
		// Acara dari LockinSpace sendiri sudah tercatat sebagai booking.
		if e.ignore || strings.HasSuffix(e.uid, "@lockinspace") {
			continue
		}
		length := e.length
		switch {
		case e.end.After(e.start):
			length = e.end.Sub(e.start)
		case length <= 0 && e.allDay:
			length = 24 * time.Hour
		}
		if length <= 0 {
			continue
		}
		add := func(start time.Time) {
			if end := start.Add(length); end.After(from) && start.Before(to) && len(out) < maxBusy {
				out = append(out, Busy{UID: e.uid, Start: start, End: end})
			}
		}
		if e.rule == "" || !e.recurrence.IsZero() {
			add(e.start)
			continue
		}
		option, err := rrule.StrToROptionInLocation(e.rule, e.start.Location())
		if err != nil || option.Freq > rrule.HOURLY {
			add(e.start)
			continue
		}
		option.Dtstart = e.start
		rule, err := rrule.NewRRule(*option)
		if err != nil {
			add(e.start)
			continue
		}
		skip := map[string]bool{}
		for _, t := range e.exdates {
			skip[t.UTC().String()] = true
		}
		next := rule.Iterator()
		for i := 0; i < maxSteps && len(out) < maxBusy; i++ {
			t, ok := next()
			if !ok || !t.Before(to) {
				break
			}
			if key := t.UTC().String(); !skip[key] && !moved[e.uid+key] {
				add(t)
			}
		}
	}
	return out, nil
}

// unfold menyambung baris yang dilipat (diawali spasi atau tab).
func unfold(r io.Reader) ([]string, error) {
	var out []string
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 64*1024), 1<<20)
	for scan.Scan() {
		l := strings.TrimRight(scan.Text(), "\r")
		switch {
		case l == "":
		case (l[0] == ' ' || l[0] == '\t') && len(out) > 0:
			out[len(out)-1] += l[1:]
		default:
			out = append(out, l)
		}
	}
	return out, scan.Err()
}

func split(line string) (name string, params map[string]string, value string) {
	head, value, _ := strings.Cut(line, ":")
	// Parameter berkutip boleh memuat titik dua.
	for strings.Count(head, `"`)%2 == 1 {
		more, rest, found := strings.Cut(value, ":")
		if !found {
			break
		}
		head, value = head+":"+more, rest
	}
	parts := strings.Split(head, ";")
	params = map[string]string{}
	for _, p := range parts[1:] {
		k, v, _ := strings.Cut(p, "=")
		params[strings.ToUpper(k)] = strings.Trim(v, `"`)
	}
	return strings.ToUpper(parts[0]), params, value
}

// moment membaca DATE atau DATE-TIME. Nama zona yang tidak dikenal (misalnya dari Outlook) dianggap zona space.
func moment(value string, params map[string]string, loc *time.Location) (time.Time, bool) {
	if len(value) == 8 {
		t, err := time.ParseInLocation("20060102", value, loc)
		if err != nil {
			return time.Time{}, false
		}
		return t, true
	}
	if strings.HasSuffix(value, "Z") {
		t, _ := time.Parse("20060102T150405Z", value)
		return t, false
	}
	if id := params["TZID"]; id != "" {
		if zone, err := time.LoadLocation(id); err == nil {
			loc = zone
		}
	}
	t, _ := time.ParseInLocation("20060102T150405", value, loc)
	return t, false
}

// duration membaca bentuk seperti P1D, PT2H30M, atau P1W.
func duration(v string) time.Duration {
	var total time.Duration
	number := ""
	for _, c := range strings.TrimPrefix(v, "+") {
		if c >= '0' && c <= '9' {
			number += string(c)
			continue
		}
		n, _ := strconv.Atoi(number)
		number = ""
		n = min(n, 1000)
		total += time.Duration(n) * map[rune]time.Duration{'W': 7 * 24 * time.Hour, 'D': 24 * time.Hour, 'H': time.Hour, 'M': time.Minute, 'S': time.Second}[c]
	}
	return total
}
