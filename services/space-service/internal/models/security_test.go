package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestURLBerbahayaDitolak(t *testing.T) {
	for _, raw := range []string{
		"javascript:alert(1)", "JaVaScRiPt:alert(1)", " javascript:alert(1)", "java\tscript:alert(1)", "data:text/html,<script>alert(1)</script>",
		"data:image/svg+xml;base64,PHN2Zz4=", "vbscript:x", "file:///etc/passwd", "//evil.test/x.jpg", "ftp://a/b",
	} {
		assert.False(t, ValidMediaURL(raw), "media: %q", raw)
		assert.False(t, ValidMapsURL(raw), "maps: %q", raw)
	}
	for _, raw := range []string{"https://a.test/x.jpg", "http://a.test/x.jpg", "/seed/a.jpg"} {
		assert.True(t, ValidMediaURL(raw), raw)
	}
	// Link Maps dibuka langsung oleh customer, jadi domain lain yang mirip juga ditolak.
	for _, raw := range []string{"https://google.com.evil.test/maps", "https://evil.test/?q=google.com/maps", "https://google.com@evil.test/maps"} {
		assert.False(t, ValidMapsURL(raw), raw)
	}
}

// Isi artikel dari /admin/blog melewati Validate sebelum disimpan.
func TestXSSDiArtikelDibersihkan(t *testing.T) {
	for _, payload := range []string{
		`<script>alert(1)</script>`, `<img src=x onerror=alert(1)>`, `<a href="javascript:alert(1)">x</a>`, `<svg onload=alert(1)>`,
		`<iframe src="javascript:alert(1)"></iframe>`, `<span style="background:url(javascript:alert(1))">x</span>`,
		`<img src="data:text/html,<script>alert(1)</script>">`, `<p onclick="alert(1)">x</p>`, `<ScRiPt>alert(1)</sCrIpT>`,
	} {
		in := BlogInput{Title: "Judul uji", Category: "artikel", Status: PostDraft, Content: "<p>Halo</p>" + payload}
		assert.Empty(t, in.Validate(), payload)
		low := strings.ToLower(in.Content)
		for _, bad := range []string{"<script", "onerror", "onclick", "onload", "javascript:", "data:", "<iframe", "<svg"} {
			assert.NotContains(t, low, bad, payload)
		}
		assert.Contains(t, low, "<p>halo</p>")
	}
}
