package services

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/storage"
)

func TestUploadsSave(t *testing.T) {
	dir := t.TempDir()
	files, err := storage.NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	u := NewUploads(files, "http://api.test")
	jpeg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 1000)...)

	m, err := u.Save(t.Context(), bytes.NewReader(jpeg))
	if err != nil || m.MediaType != models.MediaImage {
		t.Fatalf("jpeg ditolak: %+v %v", m, err)
	}
	f, err := u.Open(t.Context(), m.URL[strings.LastIndex(m.URL, "/")+1:])
	if err != nil {
		t.Fatal(err)
	}
	saved, _ := io.ReadAll(f)
	_ = f.Close()
	if !bytes.Equal(saved, jpeg) {
		t.Fatal("isi file berubah saat disimpan")
	}
	for _, bad := range []string{"", "<html><script>alert(1)</script></html>", "<svg xmlns='http://www.w3.org/2000/svg'/>"} {
		if _, err := u.Save(t.Context(), strings.NewReader(bad)); !errors.Is(err, ErrFileType) {
			t.Errorf("%q harus ditolak, dapat %v", bad, err)
		}
	}
	if _, err := u.Save(t.Context(), bytes.NewReader(append(jpeg, make([]byte, MaxImageBytes)...))); !errors.Is(err, ErrFileSize) {
		t.Errorf("file terlalu besar harus ditolak, dapat %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 1 {
		t.Errorf("file gagal harus dibersihkan, tersisa %v", left)
	}
	if _, err := u.Open(t.Context(), "../secret.jpg"); !errors.Is(err, storage.ErrNotFound) {
		t.Error("path traversal harus ditolak")
	}
}
