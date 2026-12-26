package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"time"

	"lockinspace/space-service/internal/models"
)

// WordPressMarker ada di setiap salinan artikel. Frontend melewati post yang memuatnya, karena sumber
// utamanya adalah blog_posts. Nilainya harus sama dengan MIRROR_MARKER di frontend/src/lib/wordpress.ts.
const WordPressMarker = "<!-- lockinspace:"

var errWordPressGone = errors.New("post tidak ada di WordPress")

// CMSProvider menerima salinan artikel dari /admin/blog. PostgreSQL tetap sumber utamanya.
type CMSProvider interface {
	// Enabled false berarti artikel hanya disimpan di PostgreSQL.
	Enabled() bool
	Save(ctx context.Context, p models.BlogPost, html string) (id int64, err error)
	Delete(ctx context.Context, id int64) error
}

// LocalCMS dipakai saat CMS_PROVIDER=local: tidak ada salinan di luar PostgreSQL.
type LocalCMS struct{}

func (LocalCMS) Enabled() bool { return false }

func (LocalCMS) Save(context.Context, models.BlogPost, string) (int64, error) { return 0, nil }

func (LocalCMS) Delete(context.Context, int64) error { return nil }

// NewCMSProvider memilih CMS. Namanya sudah diperiksa config.Load.
func NewCMSProvider(provider, baseURL, user, password string) CMSProvider {
	if provider == "wordpress" {
		return NewWordPress(baseURL, user, password)
	}
	return LocalCMS{}
}

// WordPress menyalin artikel lewat REST API dengan Application Password.
type WordPress struct {
	baseURL, user, password string
	client                  *http.Client
}

func NewWordPress(baseURL, user, password string) *WordPress {
	return &WordPress{baseURL, user, password, &http.Client{Timeout: 8 * time.Second}}
}

func (w *WordPress) Enabled() bool { return w.baseURL != "" && w.user != "" && w.password != "" }

func (w *WordPress) call(ctx context.Context, method, path string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, w.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.SetBasicAuth(w.user, w.password)
	req.Header.Set("Content-Type", "application/json")
	res, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return errWordPressGone
	case res.StatusCode >= 300:
		return fmt.Errorf("WordPress membalas %s", res.Status)
	case out == nil:
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

type wpItem struct {
	ID int64 `json:"id"`
}

// category mencari kategori berdasarkan slug, atau membuatnya.
func (w *WordPress) category(ctx context.Context, slug string) (int64, error) {
	var found []wpItem
	if err := w.call(ctx, http.MethodGet, "/categories?slug="+slug, nil, &found); err != nil {
		return 0, err
	}
	if len(found) > 0 {
		return found[0].ID, nil
	}
	var made wpItem
	err := w.call(ctx, http.MethodPost, "/categories", map[string]string{"slug": slug, "name": models.BlogCategories[slug]}, &made)
	return made.ID, err
}

// Save membuat atau memperbarui salinan artikel dan mengembalikan ID-nya di WordPress.
func (w *WordPress) Save(ctx context.Context, p models.BlogPost, content string) (int64, error) {
	cat, err := w.category(ctx, p.Category)
	if err != nil {
		return 0, err
	}
	if p.CoverURL != "" {
		content = fmt.Sprintf(`<p><img src="%s" alt=""></p>`, html.EscapeString(p.CoverURL)) + content
	}
	status := "draft"
	if p.Status == models.PostPublished {
		status = "publish"
	}
	body := map[string]any{
		"title": html.EscapeString(p.Title), "slug": p.Slug, "status": status, "categories": []int64{cat},
		"content": WordPressMarker + p.ID + " -->\n" + content,
	}
	var out wpItem
	if p.WPPostID != nil {
		err := w.call(ctx, http.MethodPost, fmt.Sprintf("/posts/%d", *p.WPPostID), body, &out)
		if !errors.Is(err, errWordPressGone) {
			return out.ID, err
		}
	}
	err = w.call(ctx, http.MethodPost, "/posts", body, &out)
	return out.ID, err
}

// Delete memindahkan salinannya ke tempat sampah WordPress.
func (w *WordPress) Delete(ctx context.Context, id int64) error {
	err := w.call(ctx, http.MethodDelete, fmt.Sprintf("/posts/%d", id), nil, nil)
	if errors.Is(err, errWordPressGone) {
		return nil
	}
	return err
}
