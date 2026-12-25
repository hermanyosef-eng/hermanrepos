package services

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"uuid"

	"lockinspace/space-service/internal/models"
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

// Uploads menyimpan media di disk. Untuk production, ganti dengan object storage (S3/R2).
type Uploads struct{ dir, publicAPIURL string }

func NewUploads(dir, publicAPIURL string) *Uploads { return &Uploads{dir, publicAPIURL} }

// Save menentukan tipe dari isi file. Nama dan Content-Type dari client tidak pernah dipakai.
func (u *Uploads) Save(r io.Reader) (models.Media, error) {
	return u.save(r, func(fileType, *os.File) error { return nil })
}

// save memanggil inspect setelah isinya tertulis dan sebelum file bisa diakses publik. File yang ditolak inspect langsung dihapus.
func (u *Uploads) save(r io.Reader, inspect func(fileType, *os.File) error) (m models.Media, err error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return m, err
	}
	head = head[:n]
	t, ok := fileTypes[http.DetectContentType(head)]
	if !ok {
		return m, ErrFileType
	}

	tmp, err := os.CreateTemp(u.dir, ".upload-*")
	if err != nil {
		return m, err
	}
	defer os.Remove(tmp.Name()) // Tidak berefek setelah rename berhasil.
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
	if err := tmp.Close(); err != nil {
		return m, err
	}
	name := uuid.NewV4().String() + t.ext
	if err := os.Rename(tmp.Name(), filepath.Join(u.dir, name)); err != nil {
		return m, err
	}
	return models.Media{MediaType: t.media, URL: u.publicAPIURL + "/media/" + name}, nil
}

// Path mengembalikan lokasi file, atau false jika namanya bukan buatan Save (termasuk path traversal).
func (u *Uploads) Path(name string) (string, bool) {
	return filepath.Join(u.dir, name), fileNameRe.MatchString(name)
}
