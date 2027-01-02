package services

import (
	"regexp"
	"strings"
	"time"
	"unicode"

	"lockinspace/ocr-service/internal/models"
)

var (
	// Huruf yang sering terbaca menggantikan angka di NIK.
	digitLookalikes = strings.NewReplacer("O", "0", "o", "0", "D", "0", "I", "1", "l", "1", "|", "1", "!", "1", "Z", "2", "S", "5", "b", "6", "G", "6", "B", "8", "?", "7")
	nikRe           = regexp.MustCompile(`\d{16}`)
	// Foto dan tanda tangan ada di kanan kartu, dipisah jarak lebar dari teksnya.
	columnGap = regexp.MustCompile(`\s{4,}`)
	ktpLabel  = regexp.MustCompile(`(?i)^\W*(nik|nama|tempat\W*tgl(?:\W*lahir)?|jenis\s*kelamin|alamat|rt\s*/?\s*rw|kel\s*/?\s*desa|kecamatan|agama|status(?:\W*perkawinan)?|pekerjaan|kewarganegaraan|berlaku)\b\s*[:;=]?\s*(.*)$`)
)

var (
	birthRe       = regexp.MustCompile(`^(.*?)[,.\s]+(\d{2})\s*[-./]\s*(\d{2})\s*[-./]\s*(\d{4})`)
	maritalPrefix = regexp.MustCompile(`(?i)^perkawinan\W*`)
)

// labelKey menyeragamkan label baris: "Tempat/Tgl Lahir" jadi "tempattgl", "Kel / Desa" jadi "keldesa".
func labelKey(label string) string {
	key := strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, label))
	return strings.TrimSuffix(strings.TrimSuffix(key, "lahir"), "perkawinan")
}

// ParseKTP mengambil isi KTP dari teks hasil OCR KTP.
func ParseKTP(text string) (data models.KTPData) {
	fields := map[string]string{}
	var area []string // provinsi dan kota di kepala kartu
	current := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if upper := strings.ToUpper(line); strings.HasPrefix(upper, "PROVINSI") || strings.HasPrefix(upper, "KOTA ") ||
			strings.HasPrefix(upper, "KABUPATEN") || strings.HasPrefix(upper, "JAKARTA ") {
			if len(fields) == 0 {
				area = append(area, upper)
				continue
			}
		}
		if m := ktpLabel.FindStringSubmatch(line); m != nil {
			current = labelKey(m[1])
			fields[current] = strings.TrimSpace(columnGap.Split(m[2], 2)[0])
			continue
		}
		// Alamat panjang bersambung ke baris berikutnya tanpa label.
		if current == "alamat" {
			fields["alamat"] += " " + columnGap.Split(line, 2)[0]
		}
	}

	source := fields["nik"]
	if source == "" {
		source = text
	}
	for _, line := range strings.Split(source, "\n") {
		if nik := nikRe.FindString(digitLookalikes.Replace(strings.ReplaceAll(line, " ", ""))); nik != "" {
			data.IDNumber = nik
			break
		}
	}

	clean := func(v string) string { return strings.Trim(v, " :;-.|") }
	data.Name = titleName(fields["nama"])
	data.Address = clean(fields["alamat"])
	d := &data.Details
	d.RTRW, d.Village, d.District = clean(fields["rtrw"]), clean(fields["keldesa"]), clean(fields["kecamatan"])
	d.MaritalStatus, d.Occupation = clean(fields["status"]), clean(fields["pekerjaan"])
	d.MaritalStatus = clean(maritalPrefix.ReplaceAllString(d.MaritalStatus, ""))
	for _, line := range area {
		if province, ok := strings.CutPrefix(line, "PROVINSI"); ok {
			d.Province = clean(province)
		} else {
			d.City = clean(line)
		}
	}
	if m := birthRe.FindStringSubmatch(fields["tempat"+"tgl"]); m != nil {
		d.BirthPlace = clean(strings.TrimPrefix(strings.TrimSpace(m[1]), "Lahir"))
		if born, err := time.Parse("02-01-2006", m[2]+"-"+m[3]+"-"+m[4]); err == nil {
			d.BirthDate = born.Format(time.DateOnly)
		}
	}
	switch gender := strings.ToUpper(fields["jeniskelamin"]); {
	case strings.Contains(gender, "PEREMPUAN"):
		d.Gender = "F"
	case strings.Contains(gender, "LAKI"):
		d.Gender = "M"
	}
	return data
}

// titleName merapikan nama yang di KTP ditulis kapital, dan membuang tanda baca sisa OCR.
func titleName(s string) string {
	words := strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || r == '\'' || r == '.' || r == ',' || r == '-' {
			return unicode.ToLower(r)
		}
		return ' '
	}, s))
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
