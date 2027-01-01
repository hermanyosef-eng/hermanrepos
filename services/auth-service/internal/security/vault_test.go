package security

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/storage"
)

func testKeys() Keys {
	return Keys{File: bytes.Repeat([]byte{7}, 32), Pepper: []byte("pepper-uji")}
}

func read(t *testing.T, v Vault, name string) []byte {
	t.Helper()
	f, err := v.Open(t.Context(), name)
	require.NoError(t, err)
	defer f.Close()
	data, err := io.ReadAll(f)
	require.NoError(t, err)
	return data
}

func TestVault(t *testing.T) {
	disk, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	v := NewVault(disk, testKeys())
	plain := []byte("\x89PNG foto KTP rahasia")

	require.NoError(t, v.Put(t.Context(), "baru.png", bytes.NewReader(plain), int64(len(plain)), "image/png"))
	onDisk, err := os.ReadFile(filepath.Join(disk.Dir, "baru.png"))
	require.NoError(t, err)
	assert.NotContains(t, string(onDisk), "rahasia")
	assert.Equal(t, plain, read(t, v, "baru.png"))

	require.NoError(t, os.WriteFile(filepath.Join(disk.Dir, "lama.png"), plain, 0o600))
	n, err := v.EncryptExisting(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	onDisk, err = os.ReadFile(filepath.Join(disk.Dir, "lama.png"))
	require.NoError(t, err)
	assert.NotContains(t, string(onDisk), "rahasia")
	assert.Equal(t, plain, read(t, v, "lama.png"))

	wrong := testKeys()
	wrong.File = bytes.Repeat([]byte{8}, 32)
	_, err = NewVault(disk, wrong).Open(t.Context(), "baru.png")
	assert.Error(t, err)
}

func TestHashDanSegel(t *testing.T) {
	k := testKeys()
	assert.Equal(t, k.Hash("ID", "KTP", "1"), k.Hash("ID", "KTP", "1"))
	assert.NotEqual(t, k.Hash("ID", "KTP", "1"), k.Hash("ID", "KTP", "2"))
	other := k
	other.Pepper = []byte("pepper-lain")
	assert.NotEqual(t, k.Hash("ID", "KTP", "1"), other.Hash("ID", "KTP", "1"))

	sealed, err := k.Seal("3201010101900001")
	require.NoError(t, err)
	assert.NotContains(t, sealed, "3201010101900001")
	opened, err := k.Open(sealed)
	require.NoError(t, err)
	assert.Equal(t, "3201010101900001", opened)
}
