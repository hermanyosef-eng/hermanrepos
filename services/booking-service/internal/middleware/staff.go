package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// StaffTTL adalah umur sesi portal staf, kira-kira satu shift.
const StaffTTL = 8 * time.Hour

const staffType = "staff_checkin"

// StaffClaims membatasi sesi ke satu space. PINVersion membuat sesi lama ditolak begitu PIN diganti.
type StaffClaims struct {
	Type       string `json:"typ"`
	SpaceID    string `json:"space_id"`
	PINVersion int64  `json:"pin_version"`
	jwt.RegisteredClaims
}

// staffKey berbeda dari kunci token login, jadi token staf tidak pernah diterima sebagai login di service mana pun, dan sebaliknya.
func staffKey(secret string) []byte {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("lockinspace-staff-checkin"))
	return m.Sum(nil)
}

func StaffToken(secret, spaceID string, pinVersion int64, now time.Time) (token string, expires time.Time, err error) {
	expires = now.Add(StaffTTL).Truncate(time.Second)
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, StaffClaims{staffType, spaceID, pinVersion,
		jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expires)}}).SignedString(staffKey(secret))
	return token, expires, err
}

// ParseStaff membaca header Authorization portal staf.
func ParseStaff(secret, header string) (cl StaffClaims, ok bool) {
	raw, bearer := strings.CutPrefix(header, "Bearer ")
	_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return staffKey(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return cl, bearer && err == nil && cl.Type == staffType && cl.SpaceID != "" && cl.PINVersion != 0
}
