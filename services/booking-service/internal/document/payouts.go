package document

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"time"

	"lockinspace/booking-service/internal/models"
)

// PayoutCSV untuk pembukuan admin. Nama kolomnya sama di semua bahasa, supaya bisa diimpor ke spreadsheet yang sama.
func PayoutCSV(list []models.Payout, zone *time.Location) ([]byte, error) {
	return render(func(out *bytes.Buffer) error {
		out.WriteString("\ufeff") // Supaya Excel membacanya sebagai UTF-8.
		c := csv.NewWriter(out)
		_ = c.Write([]string{"requested_at", "owner", "bank", "account_number", "account_holder", "currency", "amount", "status", "processed_at", "admin_note"})
		for _, p := range list {
			processed, note := "", ""
			if p.ProcessedAt != nil {
				processed = p.ProcessedAt.In(zone).Format(time.DateTime)
			}
			if p.AdminNote != nil {
				note = *p.AdminNote
			}
			_ = c.Write([]string{p.CreatedAt.In(zone).Format(time.DateTime), safeCell(p.OwnerName), safeCell(p.BankName), safeCell(p.AccountNumber),
				safeCell(p.AccountHolder), p.Currency, strconv.FormatInt(p.Amount, 10), p.Status, processed, safeCell(note)})
		}
		c.Flush()
		return c.Error()
	})
}
