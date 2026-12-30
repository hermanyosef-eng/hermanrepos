package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"lockinspace/auth-service/internal/models"
)

func TestParseKTP(t *testing.T) {
	got := ParseKTP(`        PROVINSI DKI JAKARTA
        JAKARTA SELATAN
NIK          : 317l0l23O5900001
Nama         : DINA KUSUMA
Tempat/Tgl Lahir : BANDUNG, 01-02-1990
Jenis Kelamin    : PEREMPUAN        Gol. Darah : O
Alamat       : JL. CONTOH KEMANG NO. 10          JAKARTA SELATAN
    RT/RW    : 004/002
    Kel/Desa : BANGKA
    Kecamatan: MAMPANG PRAPATAN
Agama        : ISLAM`)
	assert.Equal(t, models.KTPData{IDNumber: "3171012305900001", Name: "Dina Kusuma", Address: "JL. CONTOH KEMANG NO. 10",
		Details: models.KTPDetails{BirthPlace: "BANDUNG", BirthDate: "1990-02-01", Gender: "F", RTRW: "004/002", Village: "BANGKA",
			District: "MAMPANG PRAPATAN", City: "JAKARTA SELATAN", Province: "DKI JAKARTA"}}, got)
	assert.Equal(t, models.KTPData{}, ParseKTP("foto buram tanpa tulisan"))
}

func TestBacaKTPHanyaFileSendiri(t *testing.T) {
	s, _, _ := newIdentity(t)
	in := kycPhotos(t, s, ownerID)
	_, err := s.ReadKTP(t.Context(), otherID, in.IDDocument)
	assert.ErrorIs(t, err, ErrKYCFile)
	got, err := s.ReadKTP(t.Context(), ownerID, in.IDDocument)
	assert.NoError(t, err)
	assert.Empty(t, got, "tanpa penyedia OCR formulir diisi sendiri")
}
