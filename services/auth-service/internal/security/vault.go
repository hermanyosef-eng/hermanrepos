package security

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"lockinspace/auth-service/internal/storage"
)

// magic menandai file yang sudah dienkripsi, supaya file lama yang masih polos bisa dikenali.
var magic = []byte("LSENC1\n")

// Keys memegang kunci identitas. Keduanya dari environment dan tidak pernah dicatat ke log.
type Keys struct {
	File   []byte // 32 byte, AES-256-GCM
	Pepper []byte // untuk hash nomor identitas
}

// Hash adalah HMAC-SHA256 nomor dokumen, untuk menemukan nomor yang sama tanpa menyimpannya.
func (k Keys) Hash(country, documentType, number string) string {
	mac := hmac.New(sha256.New, k.Pepper)
	mac.Write([]byte(country + "|" + documentType + "|" + number))
	return hex.EncodeToString(mac.Sum(nil))
}

func (k Keys) Seal(s string) (string, error) {
	out, err := EncryptBytes([]byte(s), k.File)
	return base64.StdEncoding.EncodeToString(out), err
}

func (k Keys) Open(s string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	out, err := DecryptBytes(raw, k.File)
	return string(out), err
}

// Vault mengenkripsi file sebelum ditulis ke penyimpanan privat, dan membukanya hanya di memori.
type Vault struct {
	storage.Provider
	key []byte
}

func NewVault(files storage.Provider, keys Keys) Vault { return Vault{files, keys.File} }

func (v Vault) Put(ctx context.Context, name string, r io.Reader, _ int64, _ string) error {
	plain, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	sealed, err := EncryptBytes(plain, v.key)
	if err != nil {
		return err
	}
	sealed = append(bytes.Clone(magic), sealed...)
	return v.Provider.Put(ctx, name, bytes.NewReader(sealed), int64(len(sealed)), "application/octet-stream")
}

func (v Vault) Open(ctx context.Context, name string) (storage.File, error) {
	data, file, err := v.raw(ctx, name)
	if err != nil {
		return storage.File{}, err
	}
	if sealed, ok := bytes.CutPrefix(data, magic); ok {
		if data, err = DecryptBytes(sealed, v.key); err != nil {
			return storage.File{}, errors.New("file terenkripsi tidak bisa dibuka; periksa KTP_ENCRYPTION_KEY")
		}
	}
	return storage.File{ReadSeekCloser: memory{bytes.NewReader(data)}, Modified: file.Modified}, nil
}

func (v Vault) raw(ctx context.Context, name string) ([]byte, storage.File, error) {
	file, err := v.Provider.Open(ctx, name)
	if err != nil {
		return nil, file, err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	return data, file, err
}

// EncryptExisting mengenkripsi file yang tersimpan sebelum enkripsi dipasang. Aman diulang.
func (v Vault) EncryptExisting(ctx context.Context) (count int, err error) {
	files, err := v.Provider.List(ctx, "")
	if err != nil {
		return 0, err
	}
	for _, f := range files {
		if strings.HasPrefix(f.Name, ".") { // file sementara yang sedang ditulis
			continue
		}
		data, _, err := v.raw(ctx, f.Name)
		if err != nil {
			return count, err
		}
		if bytes.HasPrefix(data, magic) {
			continue
		}
		if err := v.Put(ctx, f.Name, bytes.NewReader(data), 0, ""); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

type memory struct{ *bytes.Reader }

func (memory) Close() error { return nil }
