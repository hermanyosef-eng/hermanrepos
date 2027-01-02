package models

import "slices"

// Kemampuan mitra, terpisah dari role. Dikirim ke service lain lewat klaim partner_capabilities di JWT.
const (
	CapSpaces      = "spaces"
	CapEvents      = "events"
	CapExperiences = "experiences"
)

var Capabilities = []string{CapSpaces, CapEvents, CapExperiences}

// PartnerCapabilities menggabungkan baris partner_capabilities dengan mode space owner. Space owner tanpa baris adalah
// akun lama, yang memang boleh melakukan ketiganya. Urutannya mengikuti Capabilities.
func (u User) PartnerCapabilities() []string {
	owner := u.IsSpaceowner || u.Role == RoleSpaceowner
	out := []string{}
	for _, c := range Capabilities {
		switch {
		case u.GrantedCapabilities == nil && owner, slices.Contains(u.GrantedCapabilities, c), c == CapSpaces && owner:
			out = append(out, c)
		}
	}
	return out
}

// ValidCapabilities menolak daftar kosong dan nilai yang tidak dikenal.
func ValidCapabilities(list []string) bool {
	return len(list) > 0 && !slices.ContainsFunc(list, func(c string) bool { return !slices.Contains(Capabilities, c) })
}
