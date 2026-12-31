// Package storage menyimpan file upload di disk atau object storage, dipilih lewat STORAGE_PROVIDER.
// Foldernya sama persis di auth-service, space-service, dan booking-service (dijaga TestStorageSamaDiSemuaService).
package storage

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrNotFound: file dengan nama itu tidak ada.
var ErrNotFound = errors.New("file tidak ditemukan")

// Provider adalah satu tempat penyimpanan. Nama file dibuat service, tidak pernah berasal dari client.
type Provider interface {
	// Put menulis file utuh: pembaca lain tidak pernah melihat isinya setengah jadi.
	Put(ctx context.Context, name string, r io.Reader, size int64, contentType string) error
	Open(ctx context.Context, name string) (File, error)
	Exists(ctx context.Context, name string) (bool, error)
	Delete(ctx context.Context, name string) error
	List(ctx context.Context, prefix string) ([]Info, error)
}

// File bisa di-seek, jadi video tetap mendukung header Range.
type File struct {
	io.ReadSeekCloser
	Modified time.Time
}

type Info struct {
	Name     string
	Modified time.Time
}

// Options kosong tidak berlaku; buat lewat FromEnv.
type Options struct {
	Kind                                          string // local, s3, minio, atau gcs
	Dir                                           string // hanya local
	Endpoint, Region, AccessKey, SecretKey, Bucket string
}

// FromEnv membaca STORAGE_PROVIDER. local memakai folder di dirKey; yang lain memakai S3_* dengan bucket di bucketKey.
func FromEnv(dirKey, bucketKey string) (Options, error) {
	env := func(key string) string { return strings.TrimSpace(os.Getenv(key)) }
	o := Options{Kind: cmp.Or(env("STORAGE_PROVIDER"), "local"), Dir: env(dirKey), Endpoint: env("S3_ENDPOINT"), Region: env("S3_REGION"),
		AccessKey: env("S3_ACCESS_KEY"), SecretKey: env("S3_SECRET_KEY"), Bucket: env(bucketKey)}
	need := map[string]string{"S3_ACCESS_KEY": o.AccessKey, "S3_SECRET_KEY": o.SecretKey, bucketKey: o.Bucket}
	switch o.Kind {
	case "local":
		need = map[string]string{dirKey: o.Dir}
	case "s3":
		need["S3_REGION"] = o.Region
		o.Endpoint = cmp.Or(o.Endpoint, "https://s3."+o.Region+".amazonaws.com")
	case "minio":
		need["S3_ENDPOINT"] = o.Endpoint
		o.Region = cmp.Or(o.Region, "us-east-1")
	case "gcs": // Lewat XML API yang kompatibel dengan S3, memakai HMAC key.
		o.Endpoint = cmp.Or(o.Endpoint, "https://storage.googleapis.com")
		o.Region = cmp.Or(o.Region, "auto")
	default:
		return o, fmt.Errorf("STORAGE_PROVIDER harus local, s3, minio, atau gcs")
	}
	for key, value := range need {
		if value == "" {
			return o, fmt.Errorf("%s wajib diisi untuk STORAGE_PROVIDER=%s", key, o.Kind)
		}
	}
	return o, nil
}

// New membuka penyimpanan dan gagal kalau bucket-nya tidak bisa dijangkau, supaya salah kunci ketahuan saat start.
func New(ctx context.Context, o Options) (Provider, error) {
	if o.Kind == "local" {
		return NewLocal(o.Dir)
	}
	return newS3(ctx, o)
}

// Local menyimpan file di satu folder.
type Local struct{ Dir string }

func NewLocal(dir string) (*Local, error) { return &Local{dir}, os.MkdirAll(dir, 0o700) }

func (l *Local) path(name string) (string, error) {
	if name == "" || name == "." || name != filepath.Base(name) || !filepath.IsLocal(name) {
		return "", ErrNotFound
	}
	return filepath.Join(l.Dir, name), nil
}

func (l *Local) Put(_ context.Context, name string, r io.Reader, _ int64, _ string) error {
	path, err := l.path(name)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(l.Dir, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // Tidak berefek setelah rename berhasil.
	_, err = io.Copy(tmp, r)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (l *Local) Open(_ context.Context, name string) (File, error) {
	path, err := l.path(name)
	if err != nil {
		return File{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return File{}, missing(err)
	}
	info, err := f.Stat()
	if err != nil {
		return File{}, errors.Join(err, f.Close())
	}
	return File{f, info.ModTime()}, nil
}

func (l *Local) Exists(_ context.Context, name string) (bool, error) {
	path, err := l.path(name)
	if err != nil {
		return false, nil
	}
	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (l *Local) Delete(_ context.Context, name string) error {
	path, err := l.path(name)
	if err != nil {
		return err
	}
	return missing(os.Remove(path))
}

func (l *Local) List(_ context.Context, prefix string) ([]Info, error) {
	entries, err := os.ReadDir(l.Dir)
	if err != nil {
		return nil, err
	}
	var out []Info
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), prefix) || e.IsDir() {
			continue
		}
		if info, err := e.Info(); err == nil { // Gagal berarti baru saja dihapus request lain.
			out = append(out, Info{e.Name(), info.ModTime()})
		}
	}
	return out, nil
}

func missing(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	return err
}
