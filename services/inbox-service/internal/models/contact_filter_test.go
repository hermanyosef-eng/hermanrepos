package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHasContact(t *testing.T) {
	for _, s := range []string{
		"WA aja 081234567890", "0812-3456-7890", "0812 3456 7890 ya", "+62 812 3456 7890", "6281234567890", "62 812-3456-7890", "(021) 555 01234",
		"0 8 1 2 3 4 5 6 7 8 9", "\uff10\uff18\uff11\uff12\uff13\uff14\uff15\uff16\uff17\uff18", "0812\u200b34567890", "+61 412 345 678", "090-1234-5678",
		"halo@brand.com", "halo @ brand . com", "halo(at)brand(dot)com", "wa.me/6281", "https://t.me/brand", "mailto:x", "Jam 08.00, telepon 0812 3456 7890",
	} {
		assert.True(t, HasContact(s), s)
	}
	for _, s := range []string{
		"", "Boleh bawa drum?", "Harga Rp1.500.000.000 per bulan", "Rp 100.000.000.000", "Buka 08.00-17.00, Sabtu 09.00-12.00", "08.00 - 17.00 09.00 - 12.00 10.00 - 11.00",
		"Tanggal 01/02/2026 dan 03/02/2026", "2026-12-28 jam 10:00", "INV-ID-202612-0001", "Jl. Contoh No. 10, Jakarta 12730", "Luas 128 m2, 4 mic, 48.000 Hz",
		"Ketemu @ lobby. Sampai nanti", "Kode 0012345",
	} {
		assert.False(t, HasContact(s), s)
	}
}
