package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIdentityKeys(t *testing.T) {
	good, pepper := strings.Repeat("ab", 32), strings.Repeat("p", minSecret)
	keys, err := identityKeys("production", good, pepper)
	assert.NoError(t, err)
	assert.Len(t, keys.File, 32)
	for name, in := range map[string][3]string{
		"kunci pendek":        {"development", "abcd", pepper},
		"kunci bukan hex":     {"development", strings.Repeat("zz", 32), pepper},
		"pepper pendek":       {"development", good, "pendek"},
		"contoh di production": {"production", exampleIdentityKey, pepper},
		"pepper contoh":       {"production", good, "change_this_pepper_to_a_long_random_value"},
	} {
		_, err := identityKeys(in[0], in[1], in[2])
		assert.Error(t, err, name)
	}
}
