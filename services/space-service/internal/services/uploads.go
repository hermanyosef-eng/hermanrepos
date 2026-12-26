package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"uuid"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/storage"
)

const (
	MaxImageBytes = 10 << 20
	MaxVideoBytes = 100 << 20
)

var (
	ErrFileType = errors.New("tipe file tidak didukung")
	ErrFileSize = errors.New("ukuran file melebihi batas")

	fileNameRe = regexp.MustCompile(`^[a-z0-9-]+\.(jpg|png|webp|mp4|webm)$`)
)

type fileType struct {
	ext, media string
	limit      int64
}

var fileTypes = map[string]fileType{
	"image/jpeg": {".jpg", models.MediaImage, MaxImageBytes},
	"image/png":  {".png", models.MediaImage, MaxImageBytes},
	"image/webp": {".webp", models.MediaImage, MaxImageBytes},
	"video/mp4":  {".mp4", models.MediaVideo, MaxVideoBytes},
	"video/webm": {".webm", models.MediaVideo, MaxVideoBytes},
}

// Uploads memeriksa media lalu menyimpannya di storage.Provider.
type Uploads struct {
	files        storage.Provider
	publicAPIURL string
}

func NewUploads(files storage.Provider, publicAPIURL string) *Uploads { return &Uploads{files, publicAPIURL} }

// Save menentukan tipe dari isi file. Nama dan Content-Type dari client tidak pernah dipakai.
func (u *Uploads) Save(ctx context.Context, r io.Reader) (models.Media, error) {
	return u.save(ctx, r, func(fileType, *os.File) error { return nil })
}

// save memanggil inspect setelah isinya tertulis dan sebelum file bisa diakses publik. File yang ditolak inspect langsung dihapus.
func (u *Uploads) save(ctx context.Context, r io.Reader, inspect func(fileType, *os.File) error) (m models.Media, err error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return m, err
	}
	head = head[:n]
	contentType := http.DetectContentType(head)
	t, ok := fileTypes[contentType]
	if !ok {
		return m, ErrFileType
	}

	// Ditampung dulu di folder sementara: ukuran dan isinya harus lolos sebelum masuk penyimpanan.
	tmp, err := os.CreateTemp("", "lockinspace-upload-*")
	if err != nil {
		return m, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	size, err := io.Copy(tmp, io.LimitReader(io.MultiReader(bytes.NewReader(head), r), t.limit+1))
	if err != nil {
		return m, err
	}
	if size > t.limit {
		return m, ErrFileSize
	}
	if err := inspect(t, tmp); err != nil {
		return m, err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return m, err
	}
	name := uuid.NewV4().String() + t.ext
	if err := u.files.Put(ctx, name, tmp, size, contentType); err != nil {
		return m, err
	}
	return models.Media{MediaType: t.media, URL: u.publicAPIURL + "/media/" + name}, nil
}

// Open membuka file, atau storage.ErrNotFound jika namanya bukan buatan Save (termasuk path traversal).
func (u *Uploads) Open(ctx context.Context, name string) (storage.File, error) {
	if !fileNameRe.MatchString(name) {
		return storage.File{}, storage.ErrNotFound
	}
	return u.files.Open(ctx, name)
}
