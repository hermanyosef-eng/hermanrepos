package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"uuid"

	"lockinspace/auth-service/internal/storage"
)

// MaxAvatarBytes adalah ukuran foto profil terbesar.
const MaxAvatarBytes = 5 << 20

var (
	ErrImageType = errors.New("file bukan gambar yang didukung")
	ErrImageSize = errors.New("gambar terlalu besar")

	imageExts  = []string{".jpg", ".jpeg", ".png", ".webp"}
	imageTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}
	// Awalan "avatar" membedakannya dari foto space di folder yang sama. Pola namanya diterima GET /media/:name.
	avatarNameRe = regexp.MustCompile(`^avatar[a-z0-9-]+\.(jpg|png|webp)$`)
)

// SetAvatar menyimpan foto profil baru lalu menghapus file yang lama.
func (a *Auth) SetAvatar(ctx context.Context, id, fileName string, r io.Reader) (string, error) {
	name, err := saveImage(ctx, a.files, "avatar-", fileName, r, MaxAvatarBytes)
	if err != nil {
		return "", err
	}
	url := strings.TrimRight(a.cfg.PublicAPIURL, "/") + "/media/" + name
	old, err := a.users.SetAvatar(ctx, id, &url)
	if err != nil {
		a.deleteAvatarFile(ctx, &url)
		return "", err
	}
	a.deleteAvatarFile(ctx, old)
	return url, nil
}

func (a *Auth) RemoveAvatar(ctx context.Context, id string) error {
	old, err := a.users.SetAvatar(ctx, id, nil)
	if err == nil {
		a.deleteAvatarFile(ctx, old)
	}
	return err
}

// saveImage memeriksa ekstensi dan isi file. Ekstensi yang disimpan mengikuti isinya, bukan nama dari client.
func saveImage(ctx context.Context, files storage.Provider, prefix, fileName string, r io.Reader, maxBytes int64) (name string, err error) {
	if !slices.Contains(imageExts, strings.ToLower(filepath.Ext(fileName))) {
		return "", ErrImageType
	}
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return "", err
	}
	contentType := http.DetectContentType(raw)
	ext, ok := imageTypes[contentType]
	if !ok {
		return "", ErrImageType
	}
	if int64(len(raw)) > maxBytes {
		return "", ErrImageSize
	}
	name = prefix + uuid.NewV4().String() + ext
	return name, files.Put(ctx, name, bytes.NewReader(raw), int64(len(raw)), contentType)
}

// deleteAvatarFile hanya menghapus foto profil buatan SetAvatar. File yang gagal dihapus tidak menggagalkan request.
func (a *Auth) deleteAvatarFile(ctx context.Context, url *string) {
	if url == nil || !avatarNameRe.MatchString(path.Base(*url)) {
		return
	}
	if err := a.files.Delete(context.WithoutCancel(ctx), path.Base(*url)); err != nil {
		slog.Warn("foto profil lama tidak terhapus", "err", err)
	}
}
