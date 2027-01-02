package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKemampuanMitra(t *testing.T) {
	for name, tc := range map[string]struct {
		user User
		want []string
	}{
		"customer biasa":               {User{Role: RoleCustomer}, []string{}},
		"space owner lama":             {User{Role: RoleCustomer, IsSpaceowner: true}, Capabilities},
		"role spaceowner lama":         {User{Role: RoleSpaceowner}, Capabilities},
		"pemandu tanpa space":          {User{Role: RoleCustomer, GrantedCapabilities: []string{CapExperiences}}, []string{CapExperiences}},
		"space owner baru, space saja": {User{Role: RoleCustomer, IsSpaceowner: true, GrantedCapabilities: []string{CapSpaces}}, []string{CapSpaces}},
		"mode space owner selalu boleh menyewakan space": {User{IsSpaceowner: true, GrantedCapabilities: []string{CapEvents}}, []string{CapSpaces, CapEvents}},
	} {
		assert.Equal(t, tc.want, tc.user.PartnerCapabilities(), name)
	}
	assert.True(t, ValidCapabilities([]string{CapEvents}))
	assert.False(t, ValidCapabilities(nil))
	assert.False(t, ValidCapabilities([]string{"admin"}))
}
