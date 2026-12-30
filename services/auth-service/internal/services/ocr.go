package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // decoder foto KTP
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"
	"unicode"

	"lockinspace/auth-service/internal/models"
)

// OCRProvider membaca isi foto KTP untuk membantu mengisi formulir. Hasilnya bukan bukti bahwa dokumennya asli.
type OCRProvider interface {
	ReadKTP(ctx context.Context, photo []byte) (models.KTPData, error)
}

const (
	ocrTimeout = 20 * time.Second
	// Foto di atas ini tidak didekode, supaya gambar kecil berdimensi raksasa tidak menghabiskan memori.
	ocrMaxPixels = 40_000_000
	ocrMinWidth  = 1600
	ocrPerHour   = 20
)

// ocrSlots membatasi OCR yang jalan bersamaan; tesseract memakai CPU penuh.
var ocrSlots = make(chan struct{}, 2)

// NewOCRProvider: "tesseract" membaca di server sendiri, "http" mengirim foto ke layanan lain. Selain itu OCR mati (nil).
func NewOCRProvider(kind, url, key string) OCRProvider {
	switch kind {
	case "tesseract":
		if path, err := exec.LookPath("tesseract"); err == nil {
			return tesseractOCR{path}
		}
		slog.Warn("tesseract tidak terpasang, OCR KTP dimatikan")
	case "http":
		if url != "" {
			return httpOCR{url, key, &http.Client{Timeout: ocrTimeout}}
		}
		slog.Warn("KYC_OCR_URL kosong, OCR KTP dimatikan")
	}
	return nil
}

// ReadKTP membaca foto KTP yang sudah diupload user itu sendiri. Kolom yang tidak terbaca dikembalikan kosong.
func (s *Identity) ReadKTP(ctx context.Context, userID, name string) (models.KTPData, error) {
	if _, err := s.kycUser(ctx, userID); err != nil {
		return models.KTPData{}, err
	}
	if m := kycNameRe.FindStringSubmatch(name); m == nil || m[1] != userID {
		return models.KTPData{}, ErrKYCFile
	}
	if s.cfg.OCR == nil || !s.ocrUses.take(userID) {
		return models.KTPData{}, nil // Formulirnya tetap bisa diisi sendiri.
	}
	file, err := s.cfg.Files.Open(ctx, name)
	if err != nil {
		return models.KTPData{}, ErrKYCFile
	}
	defer file.Close()
	photo, err := io.ReadAll(io.LimitReader(file, MaxKYCBytes))
	if err != nil {
		return models.KTPData{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, ocrTimeout)
	defer cancel()
	select {
	case ocrSlots <- struct{}{}:
		defer func() { <-ocrSlots }()
	case <-ctx.Done():
		return models.KTPData{}, nil
	}
	data, err := s.cfg.OCR.ReadKTP(ctx, photo)
	if err != nil {
		// Teks hasil bacaan tidak pernah dicatat: isinya data pribadi.
		slog.Warn("OCR KTP gagal", "err", err)
		return models.KTPData{}, nil
	}
	return data.Clean(), nil
}

type tesseractOCR struct{ path string }

func (t tesseractOCR) ReadKTP(ctx context.Context, photo []byte) (models.KTPData, error) {
	input, err := ocrImage(photo)
	if err != nil {
		return models.KTPData{}, err
	}
	cmd := exec.CommandContext(ctx, t.path, "stdin", "stdout", "-l", "ind", "--psm", "4", "-c", "preserve_interword_spaces=1")
	cmd.Stdin = bytes.NewReader(input)
	text, err := cmd.Output()
	if err != nil {
		return models.KTPData{}, fmt.Errorf("tesseract: %w", err)
	}
	return ParseKTP(string(text)), nil
}

// ocrImage mengubah foto jadi abu-abu dan memperbesar yang kecil. Format yang tidak bisa didekode di sini (WebP) diteruskan apa adanya.
func ocrImage(photo []byte) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(photo))
	if err != nil {
		return photo, nil
	}
	if int64(cfg.Width)*int64(cfg.Height) > ocrMaxPixels {
		return nil, errors.New("dimensi foto terlalu besar")
	}
	src, _, err := image.Decode(bytes.NewReader(photo))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	scale := max(1, min(4, (ocrMinWidth+b.Dx()-1)/b.Dx()))
	dst := image.NewGray(image.Rect(0, 0, b.Dx()*scale, b.Dy()*scale))
	for y := range dst.Rect.Dy() {
		for x := range dst.Rect.Dx() {
			dst.SetGray(x, y, color.GrayModel.Convert(src.At(b.Min.X+x/scale, b.Min.Y+y/scale)).(color.Gray))
		}
	}
	var out bytes.Buffer
	err = png.Encode(&out, dst)
	return out.Bytes(), err
}

// httpOCR adalah sambungan ke layanan pihak ketiga (atau adapter di depannya): POST multipart "image", balasannya
// {"id_number","name","address"}. Format layanan tertentu diterjemahkan di adapter itu.
type httpOCR struct {
	url, key string
	client   *http.Client
}

func (h httpOCR) ReadKTP(ctx context.Context, photo []byte) (data models.KTPData, err error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("image", "ktp")
	if err != nil {
		return data, err
	}
	if _, err = part.Write(photo); err != nil {
		return data, err
	}
	if err = form.Close(); err != nil {
		return data, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url, &body)
	if err != nil {
		return data, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	if h.key != "" {
		req.Header.Set("Authorization", "Bearer "+h.key)
	}
	res, err := h.client.Do(req)
	if err != nil {
		return data, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return data, fmt.Errorf("layanan OCR membalas %d", res.StatusCode)
	}
	return data, json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&data)
}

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
