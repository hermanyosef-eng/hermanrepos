package models

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	PostDraft     = "DRAFT"
	PostPublished = "PUBLISHED"

	// Artikel dari editor lama berisi Markdown sampai disimpan ulang.
	FormatMarkdown = "MARKDOWN"
	FormatHTML     = "HTML"
)

// BlogCategories memetakan slug kategori ke nama tampilannya. Slug yang sama dipakai di WordPress.
// help, faq, dan privacy tampil di /info; pemberitahuan dan artikel tampil di /blog.
var BlogCategories = map[string]string{
	"help": "Help", "faq": "FAQ", "privacy": "Privacy", "pemberitahuan": "Pemberitahuan", "artikel": "Artikel",
}

type BlogPost struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Category    string     `json:"category"`
	Content     string     `json:"content"` // HTML yang sudah disanitasi; Markdown hanya di artikel lama
	CoverURL    string     `json:"cover_url"`
	Status      string     `json:"status"`
	AuthorID    string     `json:"author_id"`
	WPPostID    *int64     `json:"wp_post_id"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Format      string     `json:"-"`
}

// PublicPost adalah artikel terbit untuk pembaca, isinya sudah menjadi HTML.
type PublicPost struct {
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Category    string    `json:"category"`
	HTML        string    `json:"html"`
	CoverURL    string    `json:"cover_url"`
	PublishedAt time.Time `json:"published_at"`
}

type BlogInput struct {
	Title    string `json:"title" binding:"max=1000"`
	Slug     string `json:"slug" binding:"max=200"` // kosong berarti dibuat dari judul
	Category string `json:"category" binding:"max=20"`
	Content  string `json:"content" binding:"max=900000"` // HTML dari editor
	CoverURL string `json:"cover_url" binding:"max=2048"`
	Status   string `json:"status" binding:"max=20"`
}

const maxSlug = 100

var (
	nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)
	slugRe    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// Slugify mengubah judul menjadi bagian URL.
func Slugify(title string) string {
	s := strings.Trim(nonSlugRe.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(s) > maxSlug {
		s = strings.TrimRight(s[:maxSlug], "-")
	}
	return s
}

func (in *BlogInput) Validate() []string {
	var errs []string
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	for _, s := range []*string{&in.Title, &in.Slug, &in.Content, &in.CoverURL} {
		*s = strings.TrimSpace(*s)
	}
	in.Content = SanitizeHTML(in.Content)
	if in.Slug == "" {
		in.Slug = Slugify(in.Title)
	}
	n := utf8.RuneCountInString(in.Title)
	check(n >= 3 && n <= 150, "Judul harus 3 sampai 150 karakter")
	check(slugRe.MatchString(in.Slug) && len(in.Slug) <= maxSlug, "Slug hanya boleh huruf kecil, angka, dan tanda hubung, maksimal 100 karakter")
	_, known := BlogCategories[in.Category]
	check(known, "Kategori harus help, faq, privacy, pemberitahuan, atau artikel")
	check(hasContent(in.Content) && len(in.Content) <= 200_000, "Isi artikel wajib diisi")
	check(in.CoverURL == "" || ValidMediaURL(in.CoverURL), "URL gambar sampul tidak valid")
	check(in.Status == PostDraft || in.Status == PostPublished, "Status harus DRAFT atau PUBLISHED")
	return errs
}
