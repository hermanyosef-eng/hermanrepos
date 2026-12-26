package services

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
func (m *memBlog) SetWordPressID(_ context.Context, _ string, id int64) error {
	m.post.WPPostID = &id
	return nil
}

// wpServer meniru WordPress REST API dan mencatat request yang mengubah data.
func wpServer(t *testing.T, gone bool) (*httptest.Server, *[]string, *map[string]any) {
	t.Helper()
	calls, last := &[]string{}, &map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, _ := r.BasicAuth(); u != "editor" || p != "app pass" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		*calls = append(*calls, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `[]`)
		case r.URL.Path == "/categories":
			_, _ = io.WriteString(w, `{"id":7}`)
		case gone && r.URL.Path == "/posts/42":
			w.WriteHeader(http.StatusNotFound)
		default:
			_ = json.NewDecoder(r.Body).Decode(last)
			id := `{"id":42}`
			if gone {
				id = `{"id":43}`
			}
			_, _ = io.WriteString(w, id)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, calls, last
}

var article = models.BlogInput{Title: "Promo <b>", Slug: "promo", Category: "artikel", Content: "<p><u>Halo</u></p>", CoverURL: "/a.jpg", Status: models.PostPublished}

func TestSinkronWordPress(t *testing.T) {
	srv, calls, last := wpServer(t, false)
	store := &memBlog{}
	b := NewBlog(store, NewWordPress(srv.URL, "editor", "app pass"))

	p, synced, err := b.Create(t.Context(), "u1", article)
	require.NoError(t, err)
	assert.True(t, synced)
	require.NotNil(t, p.WPPostID)
	assert.Equal(t, int64(42), *p.WPPostID)
	assert.Equal(t, "publish", (*last)["status"])
	assert.Equal(t, "Promo &lt;b&gt;", (*last)["title"])
	assert.Equal(t, []any{7.0}, (*last)["categories"])
	assert.Equal(t, WordPressMarker+"p1 -->\n<p><img src=\"/a.jpg\" alt=\"\"></p><p><u>Halo</u></p>", (*last)["content"])

	draft := article
	draft.Status = models.PostDraft
	_, _, err = b.Update(t.Context(), "p1", draft)
	require.NoError(t, err)
	assert.Equal(t, "draft", (*last)["status"], "draf ditarik dari WordPress")
	synced, err = b.Delete(t.Context(), "p1")
	require.NoError(t, err)
	assert.True(t, synced)
	assert.Equal(t, []string{"GET /categories", "POST /categories", "POST /posts", "GET /categories", "POST /categories", "POST /posts/42", "DELETE /posts/42"}, *calls)
}

func TestSinkronWordPressSalinanHilang(t *testing.T) {
	srv, _, _ := wpServer(t, true)
	id := int64(42)
	store := &memBlog{post: models.BlogPost{WPPostID: &id}}
	p, synced, err := NewBlog(store, NewWordPress(srv.URL, "editor", "app pass")).Update(t.Context(), "p1", article)
	require.NoError(t, err)
	assert.True(t, synced)
	assert.Equal(t, int64(43), *p.WPPostID, "dibuat ulang dengan ID baru")
}

func TestArtikelTetapTersimpanTanpaWordPress(t *testing.T) {
	srv, _, _ := wpServer(t, false)
	for name, tc := range map[string]struct {
		wp     CMSProvider
		synced bool
	}{
		"tidak dikonfigurasi": {NewWordPress(srv.URL, "", ""), true},
		"CMS_PROVIDER=local":  {NewCMSProvider("local", srv.URL, "editor", "app pass"), true},
		"password salah":      {NewWordPress(srv.URL, "editor", "salah"), false},
		"server mati":         {NewWordPress("http://127.0.0.1:1", "editor", "app pass"), false},
	} {
		t.Run(name, func(t *testing.T) {
			store := &memBlog{}
			_, synced, err := NewBlog(store, tc.wp).Create(t.Context(), "u1", article)
			require.NoError(t, err)
			assert.Equal(t, tc.synced, synced)
			assert.Equal(t, "promo", store.post.Slug)
			assert.Nil(t, store.post.WPPostID)
		})
	}
}

func TestArtikelMarkdownLamaDibukaSebagaiHTML(t *testing.T) {
	store := &memBlog{post: models.BlogPost{Content: "**Halo**", Format: models.FormatMarkdown}}
	b := NewBlog(store, NewWordPress("", "", ""))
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
	b := NewBlog(emptyBlog{}, LocalCMS{})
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
