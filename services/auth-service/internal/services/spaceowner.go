package services

import (
	"context"
	"errors"
	"strings"

	"lockinspace/auth-service/internal/models"
)

var (
	ErrEmailUnverified = errors.New("email belum diverifikasi")
	ErrPhoneUnverified = errors.New("nomor telepon belum diverifikasi")
	ErrKYCMissing      = errors.New("KYC belum diajukan")
	ErrNotSpaceowner   = errors.New("akun ini bukan space owner")
)

// InvalidError berisi semua isian yang perlu diperbaiki.
type InvalidError []string

func (e InvalidError) Error() string { return strings.Join(e, "; ") }

// BecomeSpaceowner mengaktifkan mode space owner tanpa mengganti role, lalu mengembalikan sesi dengan claim barunya.
// Email dan telepon harus sudah terverifikasi, dan KYC sudah diajukan walaupun belum diputuskan admin.
// Aman diulang: user yang sudah aktif hanya memperbarui datanya, misalnya karena jawaban sebelumnya tidak sampai.
func (a *Auth) BecomeSpaceowner(ctx context.Context, id string, in models.SpaceownerInput) (Session, error) {
	u, err := a.users.ByID(ctx, id)
	if err != nil {
		return Session{}, err
	}
	if !u.IsActive {
		return Session{}, ErrInactive
	}
	if errs := in.Normalize(u); len(errs) > 0 {
		return Session{}, InvalidError(errs)
	}
	country := deref(u.RegisteredCountry)
	if country == "" {
		country = deref(u.KYCCountry)
	}
	if u.KYCSubmitted() && deref(u.KYCCountry) != country {
		return Session{}, CountryError(models.DocCountryRule)
	}
	if in.Phone == "" {
		in.Phone = savedPhone(u) // Normalize memastikan salah satunya terisi.
	}
	if country != "" { // Kosong berarti KYC juga belum ada, dan itu ditolak di bawah.
		if in.Phone, in.PhoneUnchanged, err = phoneFor(country, in.Phone, u); err != nil {
			return Session{}, err
		}
	}
	if !u.IsSpaceowner {
		switch {
		case !u.IsVerified:
			return Session{}, ErrEmailUnverified
		case !u.PhoneVerified || (country != "" && !in.PhoneUnchanged): // Nomor baru harus diverifikasi dulu.
			return Session{}, ErrPhoneUnverified
		case !u.KYCSubmitted():
			return Session{}, ErrKYCMissing
		}
	}
	if u, err = a.users.BecomeSpaceowner(ctx, id, in); err != nil {
		return Session{}, err
	}
	return a.session(ctx, u)
}

// UpdateBrand mengubah nama toko dan kontak brand milik space owner atau admin. Status akunnya dibaca dari database, bukan dari JWT.
func (a *Auth) UpdateBrand(ctx context.Context, id string, in models.BrandInput) (models.User, error) {
	u, err := a.users.ByID(ctx, id)
	if err != nil {
		return u, err
	}
	if !u.IsSpaceowner && u.Role != models.RoleSpaceowner && !models.IsAdmin(u.Role) {
		return u, ErrNotSpaceowner
	}
	if errs := in.Normalize(u); len(errs) > 0 {
		return u, InvalidError(errs)
	}
	return a.users.UpdateBrand(ctx, id, in)
}
