package models

import (
	"fmt"
	"testing"
)

func media(videos, images int) []Media {
	var out []Media
	for i := range videos {
		out = append(out, Media{MediaType: MediaVideo, URL: fmt.Sprintf("https://cdn.test/v%d.mp4", i)})
	}
	for i := range images {
		out = append(out, Media{MediaType: MediaImage, URL: fmt.Sprintf("https://cdn.test/i%d.jpg", i)})
	}
	return out
}

func TestValidateMedia(t *testing.T) {
	duplicate := media(1, 4)
	duplicate = append(duplicate, duplicate[1])
	badURL := media(1, 5)
	badURL[0].URL = "javascript:alert(1)"

	for _, tc := range []struct {
		name  string
		media []Media
		ok    bool
	}{
		{"tepat minimum", media(1, 5), true},
		{"tanpa video", media(0, 6), false},
		{"empat foto", media(2, 4), false},
		{"foto kelima duplikat", duplicate, false},
		{"skema URL berbahaya", badURL, false},
		{"kosong", nil, false},
	} {
		if errs := ValidateMedia(tc.media); (len(errs) == 0) != tc.ok {
			t.Errorf("%s: %v", tc.name, errs)
		}
	}
}
