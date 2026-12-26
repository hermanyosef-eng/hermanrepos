package document

import (
	"slices"
	"unicode"
)

// fpdf menggambar huruf satu per satu dari kiri ke kanan. Huruf Arab harus disambung (bentuk awal, tengah, akhir) dan
// dibalik urutannya dulu, dan itulah tugas file ini. Harakat dibuang karena tidak dipakai di dokumen keuangan.

// joining: kode bentuk terpisah di blok Arabic Presentation Forms-B, dan apakah hurufnya menyambung ke huruf sesudahnya.
// Bentuknya selalu berurutan: terpisah, akhir, awal, tengah.
var joining = func() map[rune]struct {
	base rune
	both bool
} {
	out := map[rune]struct {
		base rune
		both bool
	}{}
	next := rune(0xFE81)
	for _, r := range "آأؤإئابةتثجحخدذرزسشصضطظعغفقكلمنهوىي" {
		both := !slices.Contains([]rune("آأؤإاةدذرزوى"), r)
		out[r] = struct {
			base rune
			both bool
		}{next, both}
		if both {
			next += 4
		} else {
			next += 2
		}
	}
	return out
}()

var lamAlef = map[rune]rune{'آ': 0xFEF5, 'أ': 0xFEF7, 'إ': 0xFEF9, 'ا': 0xFEFB}

func isArabic(r rune) bool {
	return r >= 0x0600 && r <= 0x06FF || r >= 0xFB50 && r <= 0xFDFF || r >= 0xFE70 && r <= 0xFEFF
}

// shape menyambung huruf Arab. Urutannya masih urutan baca.
func shape(text string) []rune {
	var in []rune
	for _, r := range text {
		if !unicode.Is(unicode.Mn, r) {
			in = append(in, r)
		}
	}
	var out []rune
	linked := false // huruf sebelumnya menyambung ke huruf ini
	for i := 0; i < len(in); i++ {
		j, ok := joining[in[i]]
		if !ok {
			out, linked = append(out, in[i]), false
			continue
		}
		if in[i] == 'ل' && i+1 < len(in) && lamAlef[in[i+1]] != 0 {
			r := lamAlef[in[i+1]]
			if linked {
				r++
			}
			out, linked = append(out, r), false
			i++
			continue
		}
		follows := false
		if i+1 < len(in) {
			_, follows = joining[in[i+1]]
		}
		form := rune(0)
		switch {
		case linked && j.both && follows:
			form = 3
		case j.both && follows:
			form = 2
		case linked:
			form = 1
		}
		out, linked = append(out, j.base+form), j.both
	}
	return out
}

var mirrored = map[rune]rune{'(': ')', ')': '(', '[': ']', ']': '['}

// visual mengembalikan huruf dalam urutan tampil dari kiri ke kanan. rtl adalah arah kalimatnya.
// Angka dan huruf Latin di dalam kalimat Arab tetap terbaca dari kiri ke kanan.
func visual(text string, rtl bool) []rune {
	runes := shape(text)
	if !slices.ContainsFunc(runes, isArabic) {
		return runes
	}
	type run struct {
		text []rune
		rtl  bool
	}
	// Tanda baca dan spasi mengikuti kedua tetangganya kalau searah, selain itu mengikuti arah kalimat.
	const neutral = 2
	kind := make([]int, len(runes))
	for i, r := range runes {
		switch {
		case isArabic(r):
			kind[i] = 1
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			kind[i] = neutral
		}
	}
	// Tanda minus dan persen menempel pada angkanya.
	for i, r := range runes {
		if r == '%' && i > 0 && kind[i-1] == 0 || r == '-' && i+1 < len(kind) && kind[i+1] == 0 {
			kind[i] = 0
		}
	}
	base := 0
	if rtl {
		base = 1
	}
	for i := 0; i < len(kind); {
		if kind[i] != neutral {
			i++
			continue
		}
		end := i
		for end < len(kind) && kind[end] == neutral {
			end++
		}
		side := base
		if i > 0 && end < len(kind) && kind[i-1] == kind[end] {
			side = kind[end]
		}
		for ; i < end; i++ {
			kind[i] = side
		}
	}
	var runs []run
	for i, r := range runes {
		if len(runs) == 0 || runs[len(runs)-1].rtl != (kind[i] == 1) {
			runs = append(runs, run{rtl: kind[i] == 1})
		}
		last := &runs[len(runs)-1]
		if m, ok := mirrored[r]; ok && last.rtl {
			r = m
		}
		last.text = append(last.text, r)
	}
	if rtl {
		slices.Reverse(runs)
	}
	var out []rune
	for _, x := range runs {
		if x.rtl {
			slices.Reverse(x.text)
		}
		out = append(out, x.text...)
	}
	return out
}
