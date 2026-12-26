package models

import (
	"strings"
	"unicode"
)

// CleanAlias merapatkan spasi dan membuang karakter tak terlihat, termasuk yang membalik arah tulisan. Sama dengan di auth-service.
func CleanAlias(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// ReservedHost: hanya admin yang boleh memakai nama LockinSpace. Spasi dan tanda baca diabaikan.
func ReservedHost(s string) []string {
	letters := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
	if strings.Contains(letters, "lockinspace") {
		return []string{"Nama alias tidak boleh memakai nama LockinSpace"}
	}
	return nil
}
