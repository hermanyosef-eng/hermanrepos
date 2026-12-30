package services

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
)

// memBlog menyimpan satu artikel di memori. Method lain memanggil BlogStore yang nil, jadi langsung panic.
type memBlog struct {
	BlogStore
	post models.BlogPost
}

func (m *memBlog) save(in models.BlogInput) models.BlogPost {
	m.post.ID, m.post.Title, m.post.Slug, m.post.Category = "p1", in.Title, in.Slug, in.Category
	m.post.Content, m.post.CoverURL, m.post.Status, m.post.Format = in.Content, in.CoverURL, in.Status, models.FormatHTML
	return m.post
}
func (m *memBlog) CreatePost(_ context.Context, _ string, in models.BlogInput) (models.BlogPost, error) {
	return m.save(in), nil
}
func (m *memBlog) UpdatePost(_ context.Context, _ string, in models.BlogInput) (models.BlogPost, error) {
	return m.save(in), nil
}
func (m *memBlog) Post(context.Context, string) (models.BlogPost, error) { return m.post, nil }
func (m *memBlog) DeletePost(context.Context, string) (models.BlogPost, error) { return m.post, nil }

func TestArtikelMarkdownLamaDibukaSebagaiHTML(t *testing.T) {
	store := &memBlog{post: models.BlogPost{Content: "**Halo**", Format: models.FormatMarkdown}}
	b := NewBlog(store)
	p, err := b.Get(t.Context(), "p1")
	require.NoError(t, err)
	assert.Equal(t, "<p><strong>Halo</strong></p>\n", p.Content)

	store.post = models.BlogPost{Content: "<p>**Halo**</p>", Format: models.FormatHTML}
	p, err = b.Get(t.Context(), "p1")
	require.NoError(t, err)
	assert.Equal(t, "<p>**Halo**</p>", p.Content)
}

func TestRenderMarkdownAman(t *testing.T) {
	out, err := RenderMarkdown("# Judul\n\n<script>alert(1)</script>\n\n[klik](javascript:alert(1)) [ok](https://a.test)")
	require.NoError(t, err)
	assert.Contains(t, out, "<h2>Judul</h2>")
	assert.Contains(t, out, `<a href="https://a.test">ok</a>`)
	assert.NotContains(t, out, "<script>")
	assert.NotContains(t, out, "javascript:")
}

// emptyBlog adalah tabel blog_posts yang kosong.
type emptyBlog struct{ BlogStore }

func (emptyBlog) Posts(context.Context) ([]models.BlogPost, error) { return nil, nil }
func (emptyBlog) PublishedPosts(context.Context, []string) ([]models.BlogPost, error) { return nil, nil }

func TestBlogKosong(t *testing.T) {
	b := NewBlog(emptyBlog{})
	all, err := b.All(t.Context())
	require.NoError(t, err)
	published, err := b.Published(t.Context(), []string{"artikel"})
	require.NoError(t, err)
	for _, list := range []any{all, published} {
		body, err := json.Marshal(list)
		require.NoError(t, err)
		assert.Equal(t, "[]", string(body))
	}
}
