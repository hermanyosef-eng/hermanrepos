package models

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"lockinspace/space-service/internal/config"
)

func TestModeRegionalHanyaMenerimaNegaranya(t *testing.T) {
	before := region
	UseRegion(config.Region{Country: "JP", Mode: config.ModeRegional})
	t.Cleanup(func() { UseRegion(before) })

	in := Region{ProvinceState: "東京都", RegencyDistrict: "渋谷区", PostalCode: "1500001"}
	assert.Empty(t, in.Validate())
	assert.Equal(t, "JP", in.Country, "tanpa country memakai negara deployment")
	assert.Equal(t, "150-0001", in.PostalCode)

	in = Region{Country: "ID", RegencyDistrict: "Jakarta"}
	assert.Equal(t, []string{"Negara harus JP"}, in.Validate())
	assert.False(t, CountryEnabled("ID"))
	assert.Equal(t, "IDR", Currency("ID"), "space lama tetap memakai mata uangnya sendiri")
}
