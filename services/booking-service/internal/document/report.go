package document

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lockinspace/booking-service/internal/models"
)

// column dipakai bersama oleh CSV dan PDF. amount mengambil angka uang; text dipakai untuk kolom lainnya.
type column struct {
	key    string
	width  float64 // bagian lebar tabel di PDF
	text   func(models.ReportRow) string
	amount func(models.ReportRow) int64
	total  func(models.ReportTotals) int64
}

var (
	colDate    = column{key: "date", width: 1.5, text: func(r models.ReportRow) string { return local(r.PaidAt, r.Timezone).Format(time.DateOnly) }}
	colInvoice = column{key: "invoice", width: 2.6, text: func(r models.ReportRow) string { return r.InvoiceNumber }}
	colSpace   = column{key: "space", width: 2.6, text: func(r models.ReportRow) string { return r.SpaceTitle }}
	colGross   = column{key: "gross", width: 2.1, amount: func(r models.ReportRow) int64 { return r.Subtotal }, total: func(t models.ReportTotals) int64 { return t.Subtotal }}
	colAddons  = column{key: "addons", width: 1.9, amount: func(r models.ReportRow) int64 { return r.Addons }, total: func(t models.ReportTotals) int64 { return t.Addons }}
	colOwner   = column{key: "ownerDiscount", width: 1.7, amount: func(r models.ReportRow) int64 { return r.OwnerDiscount }, total: func(t models.ReportTotals) int64 { return t.OwnerDiscount }}
	colSubsidy = column{key: "subsidy", width: 1.7, amount: func(r models.ReportRow) int64 { return r.PlatformDiscount }, total: func(t models.ReportTotals) int64 { return t.PlatformDiscount }}
	colRate    = column{key: "rate", width: 1.1, text: func(r models.ReportRow) string { return r.CommissionRate.String() + "%" }}
	colFee     = column{key: "commission", width: 1.7, amount: func(r models.ReportRow) int64 { return r.Commission }, total: func(t models.ReportTotals) int64 { return t.Commission }}
	colPenalty = column{key: "penalty", width: 1.5, amount: func(r models.ReportRow) int64 { return r.Penalty }, total: func(t models.ReportTotals) int64 { return t.Penalty }}
	colNet     = column{key: "net", width: 1.7, amount: func(r models.ReportRow) int64 { return r.OwnerNet }, total: func(t models.ReportTotals) int64 { return t.OwnerNet }}
	colAdmin   = column{key: "adminFee", width: 1.5, amount: func(r models.ReportRow) int64 { return r.AdminFee }, total: func(t models.ReportTotals) int64 { return t.AdminFee }}
	colTax     = column{key: "tax", width: 1.5, amount: func(r models.ReportRow) int64 { return r.Tax }, total: func(t models.ReportTotals) int64 { return t.Tax }}
	colPaid    = column{key: "total", width: 1.7, amount: func(r models.ReportRow) int64 { return r.TotalPaid }, total: func(t models.ReportTotals) int64 { return t.TotalPaid }}
)

// columnsFor: owner tidak melihat biaya admin dan subsidi, karena keduanya bukan uangnya.
func columnsFor(admin bool) []column {
	if admin {
		return []column{colDate, colInvoice, colSpace, colGross, colAddons, colSubsidy, colOwner, colFee, colPenalty, colAdmin, colTax, colPaid}
	}
	return []column{colDate, colInvoice, colSpace, colGross, colAddons, colOwner, colRate, colFee, colPenalty, colNet, colTax}
}

// safeCell mencegah nama space seperti "=HYPERLINK(...)" dijalankan sebagai rumus saat CSV dibuka di spreadsheet.
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r\n", rune(s[0])) {
		return "'" + s
	}
	return s
}

// statusLabel dipakai laporan dan invoice.
func statusLabel(cancelled bool, penalty int64) string {
	switch {
	case !cancelled:
		return "statusPaid"
	case penalty > 0:
		return "statusCancelled"
	}
	return "statusRefunded"
}

// CSV memuat angka polos tanpa pemisah ribuan. Baris TOTAL di akhir adalah jumlah semua baris di atasnya.
func CSV(r models.Report, admin bool, lang string) ([]byte, error) {
	w, cols := words{lang}, columnsFor(admin)
	return render(func(out *bytes.Buffer) error {
		out.WriteString("\ufeff") // Supaya Excel membacanya sebagai UTF-8.
		c := csv.NewWriter(out)
		head := []string{}
		for _, col := range cols {
			head = append(head, w.t(col.key))
		}
		_ = c.Write(append(head, w.t("currency"), w.t("taxRate"), w.t("status")))
		for _, row := range r.Rows {
			line := []string{}
			for _, col := range cols {
				if col.amount != nil {
					line = append(line, strconv.FormatInt(col.amount(row), 10))
				} else {
					line = append(line, safeCell(col.text(row)))
				}
			}
			_ = c.Write(append(line, row.Currency, row.TaxRate.String()+"%", w.t(statusLabel(row.Cancelled, row.Penalty))))
		}
		for _, t := range r.Totals {
			line := []string{}
			for i, col := range cols {
				switch {
				case i == 0:
					line = append(line, w.t("sum"))
				case col.total != nil:
					line = append(line, strconv.FormatInt(col.total(t), 10))
				default:
					line = append(line, "")
				}
			}
			_ = c.Write(append(line, t.Currency, "", ""))
		}
		if admin && len(r.Tickets) > 0 {
			_ = c.Write(nil)
			_ = c.Write([]string{w.t("ticketSales")})
			_ = c.Write([]string{w.t("event"), w.t("ticketCount"), w.t("gross"), w.t("commission"), w.t("organizerShare"), w.t("currency")})
			for _, t := range r.Tickets {
				_ = c.Write([]string{safeCell(t.EventTitle), strconv.FormatInt(t.Tickets, 10), strconv.FormatInt(t.Gross, 10),
					strconv.FormatInt(t.Commission, 10), strconv.FormatInt(t.OrganizerNet, 10), t.Currency})
			}
		}
		c.Flush()
		return c.Error()
	})
}

// PDF memuat ringkasan per mata uang lalu tabel semua transaksi.
func PDF(r models.Report, admin bool, lang string, now time.Time) ([]byte, error) {
	p := newPage("L", lang, fmt.Sprintf("LockinSpace %04d-%02d", r.Year, r.Month))
	p.margin = 12
	period := fmt.Sprintf("%04d-%02d", r.Year, r.Month)
	open := func() {
		p.AddPage()
		p.header(p.t("taxReport"), period)
		p.end(p.margin, p.height-8, fmt.Sprintf(p.t("page"), p.PageNo()), style{8, false, muted})
	}
	open()
	y := 44.0
	cols, table := columnsFor(admin), p.width-2*p.margin
	for _, t := range r.Totals {
		cards := []column{colGross, colAddons, colOwner, colFee, colNet, colTax}
		if admin {
			cards = []column{colGross, colAddons, colSubsidy, colFee, colAdmin, colTax}
		}
		w := table / float64(len(cards))
		for i, c := range cards {
			at := p.margin + float64(i)*w
			p.start(at, y, p.fit(p.t(c.key), style{8.5, false, muted}, w-3), style{8.5, false, muted})
			p.start(at, y+7, p.fit(p.money(c.total(t), t.Currency), style{13, true, ink}, w-3), style{13, true, ink})
		}
		y += 13
		if t.Refunds > 0 {
			p.start(p.margin, y, fmt.Sprintf(p.t("refundNote"), t.Refunds, p.money(t.Refunded, t.Currency)), style{8.5, false, muted})
			y += 6
		}
		y += 4
	}

	var sum float64
	for _, c := range cols {
		sum += c.width
	}
	cell := style{7.5, false, ink}
	draw := func(s style, text func(column) string) {
		at := p.margin
		for _, c := range cols {
			w := c.width / sum * table
			value := p.fit(text(c), s, w-2)
			if c.amount != nil { // Angka rata ke sisi akhir kolomnya.
				p.end(p.width-at-w+1, y, value, s)
			} else {
				p.start(at+1, y, value, s)
			}
			at += w
		}
	}
	head := func() {
		p.fill(p.margin, y-4.5, table, 7, soft)
		draw(style{7, true, ink}, func(c column) string { return p.t(c.key) })
		y += 7
	}
	if len(r.Rows) == 0 {
		p.start(p.margin, y, p.t("empty"), style{10, false, ink})
		y += 8
	} else {
		head()
	}
	for _, row := range r.Rows {
		if y > p.height-20 {
			open()
			y = 44
			head()
		}
		s := cell
		if row.Cancelled {
			s.color = muted
		}
		draw(s, func(c column) string {
			if c.amount != nil {
				return p.money(c.amount(row), row.Currency)
			}
			if c.key == "invoice" && row.Cancelled {
				return c.text(row) + " *"
			}
			return c.text(row)
		})
		p.rule(y + 2)
		y += 6
	}
	if admin && len(r.Tickets) > 0 {
		widths := []float64{0.4, 0.1, 0.17, 0.17, 0.16}
		line := func(s style, cells []string) {
			if y > p.height-20 {
				open()
				y = 44
			}
			at := p.margin
			for i, value := range cells {
				w := widths[i] * table
				if value = p.fit(value, s, w-2); i == 0 {
					p.start(at+1, y, value, s)
				} else { // Angka rata ke sisi akhir kolomnya.
					p.end(p.width-at-w+1, y, value, s)
				}
				at += w
			}
			y += 6
		}
		y += 6
		line(style{10, true, ink}, []string{p.t("ticketSales")})
		line(style{7, true, ink}, []string{p.t("event"), p.t("ticketCount"), p.t("gross"), p.t("commission"), p.t("organizerShare")})
		for _, t := range r.Tickets {
			line(cell, []string{t.EventTitle, strconv.FormatInt(t.Tickets, 10), p.money(t.Gross, t.Currency), p.money(t.Commission, t.Currency), p.money(t.OrganizerNet, t.Currency)})
		}
	}
	p.start(p.margin, p.height-8, p.t("reportNote"), style{8, false, muted})
	return p.output(now)
}
