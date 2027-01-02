package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // decoder foto KTP
	"image/png"
	"os/exec"

	"lockinspace/ocr-service/internal/models"
)

// Tesseract membaca foto KTP dengan binary tesseract di server ini.
type Tesseract struct{ Path string }

// ocrMaxPixels: foto di atas ini tidak didekode, supaya gambar kecil berdimensi raksasa tidak menghabiskan memori.
const (
	ocrMaxPixels = 40_000_000
	ocrMinWidth  = 1600
)

func (t Tesseract) ReadKTP(ctx context.Context, photo []byte) (models.KTPData, error) {
	input, err := ocrImage(photo)
	if err != nil {
		return models.KTPData{}, err
	}
	cmd := exec.CommandContext(ctx, t.Path, "stdin", "stdout", "-l", "ind", "--psm", "4", "-c", "preserve_interword_spaces=1")
	cmd.Stdin = bytes.NewReader(input)
	text, err := cmd.Output()
	if err != nil {
		return models.KTPData{}, fmt.Errorf("tesseract: %w", err)
	}
	return ParseKTP(string(text)), nil
}

// ocrImage mengubah foto jadi abu-abu dan memperbesar yang kecil. Format yang tidak bisa didekode di sini (WebP) diteruskan apa adanya.
func ocrImage(photo []byte) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(photo))
	if err != nil {
		return photo, nil
	}
	if int64(cfg.Width)*int64(cfg.Height) > ocrMaxPixels {
		return nil, errors.New("dimensi foto terlalu besar")
	}
	src, _, err := image.Decode(bytes.NewReader(photo))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	scale := max(1, min(4, (ocrMinWidth+b.Dx()-1)/b.Dx()))
	dst := image.NewGray(image.Rect(0, 0, b.Dx()*scale, b.Dy()*scale))
	for y := range dst.Rect.Dy() {
		for x := range dst.Rect.Dx() {
			dst.SetGray(x, y, color.GrayModel.Convert(src.At(b.Min.X+x/scale, b.Min.Y+y/scale)).(color.Gray))
		}
	}
	var out bytes.Buffer
	err = png.Encode(&out, dst)
	return out.Bytes(), err
}
