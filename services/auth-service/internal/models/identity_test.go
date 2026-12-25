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

func TestValidNIK(t *testing.T) {
	assert.True(t, ValidNIK("3201010101900001"))
	for _, s := range []string{"", "320101010190000", "32010101019000011", "320101010190000a", "3201010101900001\n", "3201 0101 0190 0001"} {
		assert.False(t, ValidNIK(s), "%q", s)
	}
}

func TestProfileCompletion(t *testing.T) {
	in := ProfileCompletion{Username: " Raka.P ", Phone: " 0812 3456 7890", Location: "Bandung "}
	assert.Empty(t, in.Normalize())
	assert.Equal(t, ProfileCompletion{"raka.p", "0812 3456 7890", "Bandung"}, in)
	assert.Len(t, (&ProfileCompletion{}).Normalize(), 3)
}
