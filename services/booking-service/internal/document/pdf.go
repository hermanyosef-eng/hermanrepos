package document

import (
	"bytes"
	_ "embed"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/go-pdf/fpdf"
)

// Noto Sans dan Noto Sans Arabic, SIL Open Font License 1.1 (fonts/OFL.txt).
var (
	//go:embed fonts/NotoSans-Regular.ttf
	sansRegular []byte
	//go:embed fonts/NotoSans-Bold.ttf
	sansBold []byte
	//go:embed fonts/NotoSansArabic-Regular.ttf
	arabicRegular []byte
	//go:embed fonts/NotoSansArabic-Bold.ttf
	arabicBold []byte
)

// Huruf Jepang dan Mandarin terlalu besar untuk ditanam, jadi dipasang Dockerfile dari paket font-droid-nonlatin.
// PDF_CJK_FONT menunjuk file .ttf lain kalau service dijalankan di luar Docker.
const defaultCJK = "/usr/share/fonts/droid-nonlatin/DroidSansFallbackFull.ttf"

var cjkFont = sync.OnceValue(func() []byte {
	path := os.Getenv("PDF_CJK_FONT")
	if path == "" {
		path = defaultCJK
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		slog.Warn("font Jepang/Mandarin tidak ada; PDF ja dan zh ditulis dalam bahasa Inggris", "err", err)
	}
	return raw
})

const (
	sans   = "sans"
	arabic = "arabic"
	cjk    = "cjk"
)

type color [3]int

var (
	ink   = color{24, 24, 27}
	muted = color{113, 113, 122}
	brand = color{109, 40, 217} // #6D28D9
	line  = color{228, 228, 231}
	soft  = color{244, 244, 245}
)

// page menggambar teks dari sisi awal kalimat: kiri, atau kanan untuk bahasa Arab.
type page struct {
	*fpdf.Fpdf
	words
	width, height, margin float64
	loaded                map[string]bool
}

func newPage(orientation, lang, title string) *page {
	if (lang == "ja" || lang == "zh") && len(cjkFont()) == 0 {
		lang = "en"
	}
	p := &page{Fpdf: fpdf.New(orientation, "mm", "A4", ""), words: words{lang}, margin: 18, loaded: map[string]bool{}}
	p.width, p.height = p.GetPageSize()
	p.SetMargins(p.margin, p.margin, p.margin)
	p.SetAutoPageBreak(false, 0)
	p.SetTitle(title, true)
	p.SetAuthor("LockinSpace", true)
	p.SetLang(lang)
	return p
}

func (p *page) use(family string, bold bool, size float64) {
	style := ""
	if bold && family != cjk {
		style = "B"
	}
	if key := family + style; !p.loaded[key] {
		data := map[string][]byte{sans: sansRegular, sans + "B": sansBold, arabic: arabicRegular, arabic + "B": arabicBold, cjk: cjkFont()}[key]
		// fpdf mengubah isi font saat menyimpan, jadi tiap dokumen memakai salinannya sendiri.
		p.AddUTF8FontFromBytes(family, style, bytes.Clone(data))
		p.loaded[key] = true
	}
	p.SetFont(family, style, size)
}

// fontFor memilih font per huruf. Huruf di luar ketiga font, misalnya emoji di nama space, diganti tanda tanya.
func fontFor(r rune) (string, rune) {
	switch {
	case isArabic(r):
		return arabic, r
	case r < 0x2E80:
		return sans, r
	case r <= 0xFFFF && len(cjkFont()) > 0:
		return cjk, r
	}
	return sans, '?'
}

type style struct {
	size  float64
	bold  bool
	color color
}

// put memproses teks per potongan font yang sama. draw false hanya mengukur lebarnya.
func (p *page) put(x, y float64, text string, s style, draw bool) (width float64) {
	runes := visual(text, p.rtl())
	p.SetTextColor(s.color[0], s.color[1], s.color[2])
	for i := 0; i < len(runes); {
		family, _ := fontFor(runes[i])
		var part []rune
		for ; i < len(runes); i++ {
			f, r := fontFor(runes[i])
			if f != family {
				break
			}
			part = append(part, r)
		}
		p.use(family, s.bold, s.size)
		if draw {
			p.Text(x+width, y, string(part))
		}
		width += p.GetStringWidth(string(part))
	}
	return width
}

// fit memotong teks yang lebih lebar dari max.
func (p *page) fit(text string, s style, max float64) string {
	if p.put(0, 0, text, s, false) <= max {
		return text
	}
	runes := []rune(text)
	for len(runes) > 1 && p.put(0, 0, string(runes)+"…", s, false) > max {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

// start menulis dari sisi awal, offset dihitung dari sisi itu. end menulis rata ke sisi seberangnya.
func (p *page) start(offset, y float64, text string, s style) {
	x := offset
	if p.rtl() {
		x = p.width - offset - p.put(0, 0, text, s, false)
	}
	p.put(x, y, text, s, true)
}

func (p *page) end(offset, y float64, text string, s style) {
	x := p.width - offset - p.put(0, 0, text, s, false)
	if p.rtl() {
		x = offset
	}
	p.put(x, y, text, s, true)
}

func (p *page) rule(y float64) {
	p.SetDrawColor(line[0], line[1], line[2])
	p.SetLineWidth(0.25)
	p.Line(p.margin, y, p.width-p.margin, y)
}

func (p *page) fill(x, y, w, h float64, c color) {
	p.SetFillColor(c[0], c[1], c[2])
	p.RoundedRect(x, y, w, h, 3, "1234", "F")
}

// header menulis nama LockinSpace di sisi awal dan judul dokumen di seberangnya.
func (p *page) header(title, subtitle string) {
	p.start(p.margin, 25, "LockinSpace", style{18, true, brand})
	p.end(p.margin, 24, title, style{13, true, ink})
	p.end(p.margin, 30, subtitle, style{9, false, muted})
	p.rule(36)
}

func (p *page) output(created time.Time) ([]byte, error) {
	p.SetCreationDate(created)
	p.SetModificationDate(created)
	return render(func(out *bytes.Buffer) error { return p.Output(out) })
}
