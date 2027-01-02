package models

import (
	"regexp"
	"strings"
)

// Nomor dikenali dari awalan +, 0, atau 62 8, lalu 9 sampai 15 angka yang boleh dipisah spasi, titik, strip, atau kurung.
// Harga, jam, tanggal, dan nomor invoice tidak termasuk. Nomor yang dieja dengan huruf tidak terdeteksi.
var (
	contactLink  = regexp.MustCompile(`(?i)(wa\.me|whatsapp\.com|t\.me|telegram\.me|line\.me|instagram\.com|m\.me)/|\b(tel|mailto):`)
	contactEmail = regexp.MustCompile(`(?i)[\w.%+-]+\s*(@|\(at\)|\[at\])\s*[\w-]+((\.[\w-]+)*\.[a-z]{2,}|\s*(\.|\(dot\)|\[dot\])\s*(com|net|org|id|co|io|au|jp)\b)`)
	contactCall  = regexp.MustCompile(`(^|[^\p{L}\d.,])(\+[ ]?\d|0|62[\s.-]{0,2}8)([\s.()-]{0,2}\d){8,14}`)
	clockOrDate  = regexp.MustCompile(`\b(([01]?\d|2[0-4])[.:][0-5]\d|\d{1,2}[/.-]\d{1,2}[/.-]20\d\d)\b`)
)

// HasContact mengenali nomor telepon, email, dan link chat di teks bebas, supaya transaksi tidak pindah ke luar LockinSpace.
// Isinya sama di auth-service (chat) dan space-service (judul dan deskripsi).
func HasContact(text string) bool {
	text = strings.Map(func(r rune) rune {
		for _, zero := range []rune{'\uff10', '\u0660', '\u06f0'} { // angka lebar penuh, Arab, dan Persia
			if r >= zero && r <= zero+9 {
				return '0' + r - zero
			}
		}
		switch r {
		case '\u200b', '\u200c', '\u200d', '\u2060', '\ufeff': // karakter tak terlihat
			return -1
		case '\uff20':
			return '@'
		case '\uff0b':
			return '+'
		case '\u2010', '\u2011', '\u2012', '\u2013', '\u2014':
			return '-'
		case '\u00a0':
			return ' '
		}
		return r
	}, text)
	return contactLink.MatchString(text) || contactEmail.MatchString(text) || contactCall.MatchString(clockOrDate.ReplaceAllString(text, "|"))
}
