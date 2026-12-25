package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// MaxAvatarBytes adalah ukuran foto profil terbesar.
const MaxAvatarBytes = 5 << 20

var (
	ErrImageType = errors.New("file bukan gambar yang didukung")
	ErrImageSize = errors.New("gambar terlalu besar")

	imageExts  = []string{".jpg", ".jpeg", ".png", ".webp"}
	imageTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}
	// Awalan "avatar" membedakannya dari foto space di folder yang sama. Pola namanya diterima GET /media/:name.
	avatarNameRe = regexp.MustCompile(`^avatar[a-z0-9]+\.(jpg|png|webp)$`)
)

// SetAvatar menyimpan foto profil baru lalu menghapus file yang lama.
func (a *Auth) SetAvatar(ctx context.Context, id, fileName string, r io.Reader) (string, error) {
	name, err := saveImage(a.cfg.UploadDir, "avatar", fileName, r, MaxAvatarBytes)
	if err != nil {
		return "", err
	}
	url := strings.TrimRight(a.cfg.PublicAPIURL, "/") + "/media/" + name
	old, err := a.users.SetAvatar(ctx, id, &url)
	if err != nil {
		a.deleteAvatarFile(&url)
		return "", err
	}
	a.deleteAvatarFile(old)
	return url, nil
}

func (a *Auth) RemoveAvatar(ctx context.Context, id string) error {
	old, err := a.users.SetAvatar(ctx, id, nil)
	if err == nil {
		a.deleteAvatarFile(old)
	}
	return err
}

// saveImage memeriksa ekstensi dan isi file. Ekstensi yang disimpan mengikuti isinya, bukan nama dari client.
func saveImage(dir, prefix, fileName string, r io.Reader, maxBytes int64) (name string, err error) {
	if !slices.Contains(imageExts, strings.ToLower(filepath.Ext(fileName))) {
		return "", ErrImageType
	}
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return "", err
	}
	ext, ok := imageTypes[http.DetectContentType(raw)]
	if !ok {
		return "", ErrImageType
	}
	if int64(len(raw)) > maxBytes {
		return "", ErrImageSize
	}
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // Tidak berefek setelah rename berhasil.
	_, err = io.Copy(tmp, bytes.NewReader(raw))
	if err = errors.Join(err, tmp.Close()); err != nil {
		return "", err
	}
	name = prefix + strings.ToLower(rand.Text()) + ext
	return name, os.Rename(tmp.Name(), filepath.Join(dir, name))
}

// deleteAvatarFile hanya menghapus foto profil buatan SetAvatar. File yang gagal dihapus tidak menggagalkan request.
func (a *Auth) deleteAvatarFile(url *string) {
	if url == nil || !avatarNameRe.MatchString(path.Base(*url)) {
		return
	}
	if err := os.Remove(filepath.Join(a.cfg.UploadDir, path.Base(*url))); err != nil {
		slog.Warn("foto profil lama tidak terhapus", "err", err)
	}
}
