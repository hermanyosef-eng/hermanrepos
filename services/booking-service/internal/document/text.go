// Package document membuat E-Receipt dan laporan pajak dalam bentuk PDF dan CSV, di tujuh bahasa.
package document

import (
	"cmp"
	"bytes"
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"lockinspace/booking-service/internal/models"
)

//go:embed labels.json
var labelsJSON []byte

// labels: kunci -> bahasa -> teks. id dan en wajib ada; bahasa yang belum diterjemahkan memakai en.
var labels = func() (out map[string]map[string]string) {
	if err := json.Unmarshal(labelsJSON, &out); err != nil {
		panic("labels.json: " + err.Error())
	}
	return out
}()

// Locales sama dengan LOCALES di frontend/src/i18n/config.ts.
var Locales = []string{"id", "en", "ja", "zh", "fr", "de", "ar"}

// words adalah teks dan format angka satu bahasa.
type words struct{ lang string }

func (w words) t(key string) string { return cmp.Or(labels[key][w.lang], labels[key]["en"]) }

func (w words) rtl() bool { return w.lang == "ar" }

var separators = map[string]string{"id": ".", "de": ".", "fr": "\u00a0"}

func (w words) digits(n int64) string {
	s, sep := strconv.FormatInt(n, 10), separators[w.lang]
	if sep == "" {
		sep = ","
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + sep + s[i:]
	}
	return s
}

var symbols = map[string]string{"IDR": "Rp", "AUD": "A$", "JPY": "¥", "MYR": "RM", "SGD": "S$"}

func (w words) money(n int64, currency string) string { return symbols[currency] + w.digits(n) }

func (w words) percent(r models.Rate) string {
	s := r.String()
	if w.lang == "id" || w.lang == "de" || w.lang == "fr" {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s + "%"
}

// taxName memakai nama resmi di negaranya, apa pun bahasa dokumennya.
func (w words) taxName(currency string) string {
	switch currency {
	case "IDR":
		return "PPN"
	case "AUD", "SGD":
		return "GST"
	case "MYR":
		return "SST"
	}
	return w.t("consumptionTax")
}

// local adalah waktu di kota space. Tanggalnya YYYY-MM-DD supaya tidak bisa salah dibaca di bahasa mana pun.
func local(t time.Time, timezone string) time.Time {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	return t.In(loc)
}

func dateTime(t time.Time, timezone string) string { return local(t, timezone).Format("2006-01-02 15:04 MST") }

func render(write func(*bytes.Buffer) error) ([]byte, error) {
	var out bytes.Buffer
	err := write(&out)
	return out.Bytes(), err
}
