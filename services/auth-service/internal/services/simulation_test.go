package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/models"
)

func TestSimulasiAkun(t *testing.T) {
	f, err := readSimulation("../../../../docs/seed/" + simulationFile)
	require.NoError(t, err)
	require.Len(t, f.Users, 5)
	seen := map[string]bool{}
	for _, u := range f.Users {
		assert.False(t, seen[u.Email] || seen[u.Phone], u.Email)
		seen[u.Email], seen[u.Phone] = true, true
		owner := u.OwnerDisplayName != "" && u.Role != models.RoleSuperadmin
		verified := owner || u.Username == "customer1" // satu customer contoh yang sudah terverifikasi
		assert.Equal(t, verified, u.KYC != nil, u.Email)
		if verified {
			assert.Equal(t, "admin@lockinspace.test", u.Reviewer)
			assert.NotEmpty(t, u.BankCode)
		}
	}
	for _, name := range []string{"ktp", "selfie", "depan", "kiri", "kanan"} {
		assert.Regexp(t, kycNameRe, "00000000-0000-4000-8000-000000000001_contoh-identitas-simulasi-"+name+".jpg")
	}
}
