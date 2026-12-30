package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAdminGate(t *testing.T) {
	now := time.Now()
	past, future := now.Add(-time.Minute), now.Add(time.Hour)
	pending, rejected := KYCPending, KYCRejected
	for name, tc := range map[string]struct {
		user User
		want string
	}{
		"co_admin baru":                 {User{Role: RoleCoAdmin, MustChangePassword: true, PasswordExpiresAt: &future, KYCStatus: &pending}, GatePassword},
		"password lewat 30 hari":        {User{Role: RoleCoAdmin, PasswordExpiresAt: &past, KYCStatus: &pending}, GatePassword},
		"password habis tepat sekarang": {User{Role: RoleCoAdmin, PasswordExpiresAt: &now, KYCStatus: &pending}, GatePassword},
		"belum KYC":                     {User{Role: RoleCoAdmin, PasswordExpiresAt: &future}, GateKYC},
		"KYC ditolak":                   {User{Role: RoleCoAdmin, PasswordExpiresAt: &future, KYCStatus: &rejected}, GateKYC},
		"co_admin lengkap":              {User{Role: RoleCoAdmin, PasswordExpiresAt: &future, KYCStatus: &pending}, ""},
		"superadmin selalu bebas":       {User{Role: RoleSuperadmin, MustChangePassword: true, PasswordExpiresAt: &past}, ""},
		"customer tidak terikat":        {User{Role: RoleCustomer, MustChangePassword: true, PasswordExpiresAt: &past}, ""},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, tc.want, tc.user.AdminGate(now)) })
	}
}

func TestNomorDokumenPerNegara(t *testing.T) {
	const (
		mismatch  = "Jenis dokumen ini tidak diterima untuk negara yang dipilih"
		nik       = "NIK harus 16 digit angka"
		passport  = "Nomor paspor harus 6 sampai 9 huruf atau angka"
		au        = "Nomor dokumen harus 6 sampai 12 huruf atau angka"
		jp        = "Nomor dokumen harus 12 digit angka"
		residence = "Nomor kartu residen harus 12 huruf atau angka"
	)
	for _, tc := range []struct{ country, doc, number, want string }{
		{"ID", DocKTP, "3201010101900001", ""},
		{"ID", DocKTP, "320101010190000", nik},
		{"ID", DocKTP, "32010101019000011", nik},
		{"ID", DocKTP, "320101010190000A", nik},
		{"ID", DocKTP, "3201010101900001\n", nik},
		{"ID", DocKTP, "3201 0101 0190 0001", nik},
		{"ID", DocPassport, "A1234567", ""},
		{"AU", DocDriverLicense, "123456", ""},
		{"AU", DocDriverLicense, "AB1234567890", ""},
		{"AU", DocDriverLicense, "12345", au},
		{"AU", DocDriverLicense, "AB12345678901", au},
		{"AU", DocDriverLicense, "1234-5678", au},
		{"AU", DocPhotoID, "12345678", ""},
		{"AU", DocPassport, "PA1234567", ""},
		{"AU", DocPassport, "PA123", passport},
		{"AU", DocPassport, "PA12345678", passport},
		{"JP", DocMyNumber, "123456789012", ""},
		{"JP", DocMyNumber, "12345678901", jp},
		{"JP", DocMyNumber, "1234567890123", jp},
		{"JP", DocMyNumber, "12345678901A", jp},
		{"JP", DocDriverLicense, "123456789012", ""},
		{"JP", DocDriverLicense, "12345678", jp},
		{"JP", DocResidenceCard, "AB12345678CD", ""},
		{"JP", DocResidenceCard, "AB12345678C", residence},
		{"JP", DocPassport, "TK1234567", ""},
		{"ID", DocMyNumber, "123456789012", mismatch},
		{"AU", DocKTP, "3201010101900001", mismatch},
		{"JP", DocPhotoID, "12345678", mismatch},
		{"ID", "", "3201010101900001", mismatch},
		{"", DocKTP, "3201010101900001", "Negara dokumen harus ID, AU, JP, MY, SG"},
		{"US", DocPassport, "A1234567", "Negara dokumen harus ID, AU, JP, MY, SG"},
	} {
		assert.Equal(t, tc.want, checkIDNumber(tc.country, tc.doc, tc.number), "%s %s %q", tc.country, tc.doc, tc.number)
	}
	in := KYCInput{Country: "AU", DocumentType: DocPassport, IDNumber: " pa1234567 ", IDDocument: "a", SelfieWithID: "b", Photo360: []string{"c", "d", "e"}}
	assert.Empty(t, in.Normalize())
	assert.Equal(t, "PA1234567", in.IDNumber, "huruf kecil dirapikan")
}

func TestProfileCompletion(t *testing.T) {
	in := ProfileCompletion{Username: " Raka.P ", Phone: " 0812 3456 7890", Location: "Bandung "}
	assert.Empty(t, in.Normalize())
	assert.Equal(t, ProfileCompletion{"raka.p", "0812 3456 7890", "Bandung"}, in)
	assert.Len(t, (&ProfileCompletion{}).Normalize(), 3)
}
