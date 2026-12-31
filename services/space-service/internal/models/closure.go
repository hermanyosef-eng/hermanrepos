package models

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	StatusAvailable   = "AVAILABLE"
	StatusMaintenance = "MAINTENANCE"
	StatusClosed      = "CLOSED"
)

// Closure adalah status operasional ruangan. Tanggalnya "YYYY-MM-DD" waktu setempat; kosong berarti tanpa batas.
type Closure struct {
	Status      string `json:"status"`
	StatusNote  string `json:"status_note"`
	ClosedFrom  string `json:"closed_from"`
	ClosedUntil string `json:"closed_until"`
}

func (c *Closure) validate() []string {
	if c.Status == "" || c.Status == StatusAvailable {
		*c = Closure{Status: StatusAvailable}
		return nil
	}
	var errs []string
	c.StatusNote = strings.TrimSpace(c.StatusNote)
	if c.Status != StatusMaintenance && c.Status != StatusClosed {
		errs = append(errs, "Status ruangan tidak dikenal")
	}
	if utf8.RuneCountInString(c.StatusNote) > 300 || HasContact(c.StatusNote) {
		errs = append(errs, "Catatan status maksimal 300 karakter, tanpa nomor atau alamat kontak")
	}
	for _, date := range []string{c.ClosedFrom, c.ClosedUntil} {
		if _, err := time.Parse(time.DateOnly, date); date != "" && err != nil {
			errs = append(errs, "Tanggal status harus berformat YYYY-MM-DD")
		}
	}
	if c.ClosedFrom != "" && c.ClosedUntil != "" && c.ClosedUntil < c.ClosedFrom {
		errs = append(errs, "Tanggal selesai tidak boleh sebelum tanggal mulai")
	}
	return errs
}
