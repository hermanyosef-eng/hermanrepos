package models

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// BillingDays: data pembeli masih bisa diisi atau diperbaiki sampai sekian hari setelah sesi.
const BillingDays = 7

// Billing adalah perusahaan yang namanya dicantumkan di kwitansi. Semua kosong berarti tanpa data perusahaan.
type Billing struct {
	CompanyName string `json:"company_name"`
	TaxID       string `json:"tax_id"` // NPWP atau nomor pajak lain
	Address     string `json:"address"`
}

var taxID = regexp.MustCompile(`^[0-9A-Za-z .-]{5,30}$`)

func (b *Billing) Normalize() string {
	b.CompanyName, b.TaxID, b.Address = strings.TrimSpace(b.CompanyName), strings.TrimSpace(b.TaxID), strings.TrimSpace(b.Address)
	switch {
	case b.CompanyName == "" && (b.TaxID != "" || b.Address != ""):
		return "Nama perusahaan wajib diisi"
	case utf8.RuneCountInString(b.CompanyName) > 150 || utf8.RuneCountInString(b.Address) > 300:
		return "Nama maksimal 150 karakter dan alamat 300 karakter"
	case b.TaxID != "" && !taxID.MatchString(b.TaxID):
		return "Nomor pajak (NPWP) tidak valid"
	}
	return ""
}

// CanBill: booking lunas yang tidak batal, belum lewat batas pengisian.
func (b Booking) CanBill(now time.Time) bool {
	return b.PaidAt != nil && b.Status != StatusCancelled && now.Before(b.EndTime.AddDate(0, 0, BillingDays))
}
