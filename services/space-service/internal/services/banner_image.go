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

type BannerImage struct {
	ImageURL    string `json:"image_url"`
	ImageWidth  int    `json:"image_width"`
	ImageHeight int    `json:"image_height"`
}

// SaveBanner menyimpan gambar banner. Tipe dan dimensinya dibaca dari isi file; SVG dan video ditolak.
func (u *Uploads) SaveBanner(ctx context.Context, r io.Reader) (img BannerImage, err error) {
	m, err := u.save(ctx, r, func(t fileType, f *os.File) error {
		if t.media != models.MediaImage {
			return ErrFileType
		}
		img.ImageWidth, img.ImageHeight, err = bannerSize(f)
		return err
	})
	img.ImageURL = m.URL
	return img, err
}

// BannerSize mengukur ulang gambar yang sudah diupload, jadi image_url dari client tidak bisa melewati pemeriksaan ukuran.
func (u *Uploads) BannerSize(ctx context.Context, url string) (width, height int, err error) {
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
	return bannerSize(f)
}

// bannerSize hanya membaca header gambar, tidak membongkar pikselnya.
func bannerSize(f io.ReadSeeker) (width, height int, err error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0, err
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, ErrFileType
	}
	if cfg.Width < models.MinBannerWidth || cfg.Height < models.MinBannerHeight {
		return 0, 0, ErrImageSize
	}
	return cfg.Width, cfg.Height, nil
}
