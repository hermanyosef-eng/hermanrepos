package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeHTMLMempertahankanFormatEditor(t *testing.T) {
	for _, html := range []string{
		`<h1 style="text-align: center">Judul</h1>`,
		`<p><strong>a</strong><em>b</em><u>c</u><s>d</s></p>`,
		`<p><span style="color: #dc2626; font-family: Georgia, serif">teks</span></p>`,
		`<p><span style="color: rgb(220, 38, 38)">teks</span></p>`,
		`<p><mark style="background-color: #fde68a">teks</mark></p>`,
		`<ul><li><p>a</p></li></ul><ol start="3"><li><p>b</p></li></ol>`,
		`<p><a href="https://a.test/x">tautan</a></p><img src="http://localhost:8000/api/v1/media/a.jpg" alt="Ruang utama">`,
	} {
		assert.Equal(t, html, SanitizeHTML(html))
	}
}

func TestSanitizeHTMLMembuangYangBerbahaya(t *testing.T) {
	for in, want := range map[string]string{
		`<p onclick="x()">a</p><script>alert(1)</script>`:                      `<p>a</p>`,
		`<img src="x" onerror="alert(1)">`:                                      `<img src="x">`,
		`<a href="javascript:alert(1)">a</a>`:                                   `a`,
		`<iframe src="https://evil.test"></iframe><p>a</p>`:                     `<p>a</p>`,
		`<p style="position: fixed; text-align: right">a</p>`:                   `<p style="text-align: right">a</p>`,
		`<p><span style="color: url(https://evil.test)">a</span></p>`:           `<p><span>a</span></p>`,
		`<p><mark style="background-color: expression(alert(1))">a</mark></p>`: `<p><mark>a</mark></p>`,
	} {
		assert.Equal(t, want, SanitizeHTML(in))
	}
}

func TestIsiArtikelKosong(t *testing.T) {
	for content, valid := range map[string]bool{
		"": false, "<p></p>": false, "<p> &nbsp; </p>": false, "<script>x</script>": false,
		"<p>a</p>": true, `<img src="/a.jpg">`: true,
	} {
		in := BlogInput{Title: "Judul", Category: "artikel", Status: PostDraft, Content: content}
		assert.Equal(t, valid, len(in.Validate()) == 0, content)
	}
}
