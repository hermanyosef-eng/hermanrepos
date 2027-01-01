package document

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/models"
)

var paidAt = time.Date(2026, 11, 30, 20, 15, 0, 0, time.UTC) // Sudah 1 Desember di Jakarta.

func ptr[T any](v T) *T { return &v }

func receipt(title string) models.Receipt {
	v := models.Voucher{ID: "v", CreatedByRole: models.VoucherByOwner, VoucherInput: models.VoucherInput{Code: "HEMAT20", Percent: 2000}}
	return models.Receipt{CustomerName: "Sari Wijaya", Booking: models.Booking{
		SpaceTitle: title, StartTime: paidAt.Add(48 * time.Hour), EndTime: paidAt.Add(51 * time.Hour), DurationHours: 3, Currency: "IDR", Timezone: "Asia/Jakarta",
		Status: models.StatusConfirmed, PaymentRefID: ptr("PAY-1"), InvoiceNumber: ptr("INV-ID-202612-0001"), PaidAt: &paidAt,
		Price: models.Calculate(450_000, 0, models.Fees{Admin: 5000, Tax: 1100}, 2500, &v),
	}}
}

func report(n int) models.Report {
	r := models.Report{Year: 2026, Month: 12, Totals: []models.ReportTotals{{Currency: "IDR", Transactions: int64(n), Subtotal: 450_000, OwnerDiscount: 90_000,
		Tax: 39_600, AdminFee: 5000, TotalPaid: 404_600, Commission: 90_000, Penalty: 180_000, OwnerNet: 450_000, Refunds: 1, Refunded: 180_000}}}
	for i := range n {
		row := models.ReportRow{InvoiceNumber: fmt.Sprintf("INV-ID-202612-%04d", i+1), PaidAt: paidAt, SpaceTitle: "=HYPERLINK(\"x\")", Currency: "IDR", Timezone: "Asia/Jakarta",
			Subtotal: 450_000, OwnerDiscount: 90_000, AdminFee: 5000, TaxRate: 1100, Tax: 39_600, TotalPaid: 404_600, CommissionRate: 2500, Commission: 90_000, OwnerNet: 270_000, PayoutStatus: models.PayoutHeld}
		if i == 1 {
			row = models.ReportRow{InvoiceNumber: row.InvoiceNumber, PaidAt: paidAt, SpaceTitle: "Ruang", Currency: "IDR", Timezone: "Asia/Jakarta", TaxRate: 1100, CommissionRate: 2500,
				AdminFee: 5000, Tax: 39_600, TotalPaid: 224_600, Penalty: 180_000, OwnerNet: 180_000, Refunded: 180_000, Cancelled: true, PayoutStatus: models.PayoutReady}
		}
		r.Rows = append(r.Rows, row)
	}
	return r
}

// save menulis contoh PDF kalau PDF_SAMPLES diisi, untuk diperiksa dengan mata.
func save(t *testing.T, name string, body []byte) {
	t.Helper()
	if dir := os.Getenv("PDF_SAMPLES"); dir != "" {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), body, 0o644))
	}
}

func TestLabelLengkap(t *testing.T) {
	for key, texts := range labels {
		for _, lang := range []string{"id", "en"} {
			assert.NotEmpty(t, texts[lang], "%s %s", key, lang)
		}
		for lang := range texts {
			assert.Contains(t, Locales, lang)
			assert.Equal(t, strings.Count(texts["en"], "%"), strings.Count(texts[lang], "%"), "%s %s", key, lang)
		}
	}
}

func TestPDFSemuaBahasa(t *testing.T) {
	for _, lang := range Locales {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			body, err := Receipt(receipt("Studio Musik Cihampelas, 音楽室 استوديو (A) 🎵"), lang)
			require.NoError(t, err)
			assert.True(t, bytes.HasPrefix(body, []byte("%PDF-")))
			save(t, "receipt-"+lang+".pdf", body)
			kontak := receipt("Studio")
			kontak.HostContact = &models.HostContact{Phone: "+6281234567801", Email: "halo@kemang.example"}
			body, err = Receipt(kontak, lang)
			require.NoError(t, err)
			save(t, "receipt-kontak-"+lang+".pdf", body)
			batal := receipt("Studio")
			batal.Status, batal.CancelPenaltyAmount, batal.RefundAmount = models.StatusCancelled, 180_000, 180_000
			body, err = Receipt(batal, lang)
			require.NoError(t, err)
			save(t, "receipt-batal-"+lang+".pdf", body)
			for _, admin := range []bool{true, false} {
				body, err = PDF(report(40), admin, lang, paidAt)
				require.NoError(t, err)
				assert.True(t, bytes.HasPrefix(body, []byte("%PDF-")))
				assert.Equal(t, 2, bytes.Count(body, []byte("/Type /Page\n")))
				save(t, fmt.Sprintf("report-%v-%s.pdf", admin, lang), body)
			}
			_, err = PDF(models.Report{Year: 2026, Month: 1}, true, lang, paidAt)
			assert.NoError(t, err, "bulan tanpa transaksi")
		})
	}
}

func TestCSV(t *testing.T) {
	read := func(admin bool) [][]string {
		body, err := CSV(report(2), admin, "id")
		require.NoError(t, err)
		assert.True(t, bytes.HasPrefix(body, []byte("\ufeff")))
		rows, err := csv.NewReader(bytes.NewReader(body[3:])).ReadAll()
		require.NoError(t, err)
		require.Len(t, rows, 4)
		return rows
	}
	rows := read(false)
	assert.Equal(t, []string{"Tanggal bayar", "Nomor invoice", "Space", "Pendapatan kotor", "Add-on", "Diskon owner", "Tarif komisi", "Komisi platform", "Denda batal", "Pendapatan bersih", "Pajak", "Mata uang", "Tarif pajak", "Status"}, rows[0])
	assert.Equal(t, []string{"2026-12-01", "INV-ID-202612-0001", `'=HYPERLINK("x")`, "450000", "0", "90000", "25%", "90000", "0", "270000", "39600", "IDR", "11%", "Lunas"}, rows[1])
	assert.Equal(t, []string{"0", "0", "0", "25%", "0", "180000", "180000", "39600", "IDR", "11%", "Dibatalkan dengan denda"}, rows[2][3:])
	assert.Equal(t, []string{"TOTAL", "", "", "450000", "0", "90000", "", "90000", "180000", "450000", "39600", "IDR", "", ""}, rows[3])
	assert.Contains(t, read(true)[0], "Subsidi platform")
}

func TestHurufArab(t *testing.T) {
	assert.Equal(t, []rune{0xFEE3, 0xFEAA, 0xFED3, 0xFEEE, 0xFEC9}, shape("مدفوع"))
	assert.Equal(t, []rune{0xFEB3, 0xFEFC, 0xFEE1}, shape("سلام"), "lam dan alef menyatu")
	assert.Equal(t, "INV-1", string(visual("INV-1", true)))
	assert.Equal(t, "12 \uFE8E\uFEE3", string(visual("ما 12", true)), "angka tetap terbaca dari kiri")
	assert.Equal(t, "Studio (A) *", string(visual("Studio (A) *", true)))
	assert.Equal(t, "-Rp5", string(visual("-Rp5", true)))
	assert.Equal(t, "PPN 11%", string(visual("PPN 11%", true)))
}

func TestFormatAngka(t *testing.T) {
	assert.Equal(t, "Rp1.250.000", words{"id"}.money(1_250_000, "IDR"))
	assert.Equal(t, "A$950", words{"en"}.money(950, "AUD"))
	assert.Equal(t, "¥12,000", words{"ja"}.money(12_000, "JPY"))
	assert.Equal(t, "12,5%", words{"de"}.percent(1250))
}

func TestTiketDiLaporanAdmin(t *testing.T) {
	r := report(1)
	r.Tickets = []models.TicketRevenue{{EventTitle: "=Konser", Currency: "IDR", Tickets: 2, Gross: 100_000, Commission: 20_000, OrganizerNet: 80_000}}
	body, err := CSV(r, true, "id")
	require.NoError(t, err)
	assert.Contains(t, string(body), "Penjualan tiket event")
	assert.Contains(t, string(body), "'=Konser,2,100000,20000,80000,IDR")
	owner, err := CSV(r, false, "id")
	require.NoError(t, err)
	assert.NotContains(t, string(owner), "Konser")
	_, err = PDF(r, true, "ar", paidAt)
	assert.NoError(t, err)
}
