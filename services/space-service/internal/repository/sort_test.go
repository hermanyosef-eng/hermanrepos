package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrderBy(t *testing.T) {
	assert.Contains(t, orderBy["price_asc"], "s.price_per_hour ASC")
	assert.Contains(t, orderBy["price_desc"], "s.price_per_hour DESC")
	assert.Contains(t, orderBy["capacity_asc"], "s.max_capacity ASC")
	assert.Contains(t, orderBy["capacity_desc"], "s.max_capacity DESC")
	assert.Contains(t, orderBy["rating_desc"], "round(s.avg_rating, 1) DESC, s.review_count DESC")
	for sort, sql := range orderBy {
		assert.True(t, ValidSort(sort))
		assert.Regexp(t, `s\.id$`, sql, "%s harus berakhir di id supaya pembagian halaman stabil", sort)
	}
	assert.False(t, ValidSort(""))
	assert.False(t, ValidSort("price"))
}
