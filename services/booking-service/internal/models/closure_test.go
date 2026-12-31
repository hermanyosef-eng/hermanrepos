package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestClosureBlocks(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2027, 1, day, hour, 0, 0, 0, time.UTC) }
	c := Closure{Status: "MAINTENANCE", ClosedFrom: "2027-01-10", ClosedUntil: "2027-01-12"}
	assert.False(t, c.Blocks(at(9, 22), at(10, 0)), "selesai tepat tengah malam sebelum ditutup")
	assert.True(t, c.Blocks(at(9, 23), at(10, 1)))
	assert.True(t, c.Blocks(at(12, 20), at(12, 22)))
	assert.False(t, c.Blocks(at(13, 9), at(13, 11)))
	assert.True(t, Closure{Status: "CLOSED"}.Blocks(at(1, 9), at(1, 10)), "tanpa tanggal berarti sampai diubah")
	assert.False(t, Closure{Status: "AVAILABLE"}.Blocks(at(1, 9), at(1, 10)))
}
