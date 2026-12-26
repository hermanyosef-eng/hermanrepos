package services

import (
	"context"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"

	_ "golang.org/x/image/webp"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/storage"
)

var (
	ErrImageSize   = errors.New("dimensi gambar di bawah batas minimum")
	ErrNotUploaded = errors.New("gambar bukan hasil upload")
)

// UploadedImage adalah gambar banner atau gambar panduan FAQ yang baru disimpan.
type UploadedImage struct {
	ImageURL    string `json:"image_url"`
	ImageWidth  int    `json:"image_width"`
	ImageHeight int    `json:"image_height"`
}

// SaveImage menyimpan satu gambar. Tipe dan dimensinya dibaca dari isi file; SVG dan video ditolak.
func (u *Uploads) SaveImage(ctx context.Context, r io.Reader) (UploadedImage, error) {
	return u.saveImage(ctx, r, imageSize)
}

// SaveBanner seperti SaveImage, dengan ukuran minimum banner.
func (u *Uploads) SaveBanner(ctx context.Context, r io.Reader) (UploadedImage, error) {
	return u.saveImage(ctx, r, bannerSize)
}

type measure func(io.ReadSeeker) (width, height int, err error)

func (u *Uploads) saveImage(ctx context.Context, r io.Reader, size measure) (img UploadedImage, err error) {
	m, err := u.save(ctx, r, func(t fileType, f *os.File) error {
		if t.media != models.MediaImage {
			return ErrFileType
		}
		img.ImageWidth, img.ImageHeight, err = size(f)
		return err
	})
	img.ImageURL = m.URL
	return img, err
}

// ImageSize mengukur ulang gambar yang sudah diupload. ErrNotUploaded berarti url dari client bukan hasil upload ke sini.
func (u *Uploads) ImageSize(ctx context.Context, url string) (width, height int, err error) {
	return u.uploadedSize(ctx, url, imageSize)
}

// BannerSize seperti ImageSize, dengan ukuran minimum banner.
func (u *Uploads) BannerSize(ctx context.Context, url string) (width, height int, err error) {
	return u.uploadedSize(ctx, url, bannerSize)
}

func (u *Uploads) uploadedSize(ctx context.Context, url string, size measure) (width, height int, err error) {
	name, ours := strings.CutPrefix(url, u.publicAPIURL+"/media/")
	if !ours {
		return 0, 0, ErrNotUploaded
	}
	f, err := u.Open(ctx, name)
	if errors.Is(err, storage.ErrNotFound) {
		return 0, 0, ErrNotUploaded
	}
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	return size(f)
}

// imageSize hanya membaca header gambar, tidak membongkar pikselnya.
func imageSize(f io.ReadSeeker) (width, height int, err error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0, err
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, ErrFileType
	}
	return cfg.Width, cfg.Height, nil
}

func bannerSize(f io.ReadSeeker) (width, height int, err error) {
	width, height, err = imageSize(f)
	if err == nil && (width < models.MinBannerWidth || height < models.MinBannerHeight) {
		err = ErrImageSize
	}
	return width, height, err
}
