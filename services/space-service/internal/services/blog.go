package services

import (
	"bytes"
	"context"
	"log/slog"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"lockinspace/space-service/internal/models"
)

// BlogStore menyimpan artikel. Implementasinya repository.Repo.
type BlogStore interface {
	Posts(ctx context.Context) ([]models.BlogPost, error)
	Post(ctx context.Context, id string) (models.BlogPost, error)
	PublishedPosts(ctx context.Context, categories []string) ([]models.BlogPost, error)
	PublishedPost(ctx context.Context, slug string) (models.BlogPost, error)
	CreatePost(ctx context.Context, authorID string, in models.BlogInput) (models.BlogPost, error)
	UpdatePost(ctx context.Context, id string, in models.BlogInput) (models.BlogPost, error)
	DeletePost(ctx context.Context, id string) (models.BlogPost, error)
	SetWordPressID(ctx context.Context, id string, wpID int64) error
}

// Blog menyimpan artikel di PostgreSQL lalu menyalinnya ke CMSProvider.
type Blog struct {
	store BlogStore
	cms   CMSProvider
}

func NewBlog(store BlogStore, cms CMSProvider) *Blog { return &Blog{store, cms} }

// Pengaturan bawaan goldmark membuang HTML mentah dan link javascript:, jadi hasilnya aman ditampilkan.
// Judul halaman sudah memakai h1, jadi "# Judul" di dalam isi diturunkan menjadi h2.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(lowerHeadings{}, 100))))

type lowerHeadings struct{}

func (lowerHeadings) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering && h.Level == 1 {
			h.Level = 2
		}
		return ast.WalkContinue, nil
	})
}

func RenderMarkdown(src string) (string, error) {
	var out bytes.Buffer
	err := markdown.Convert([]byte(src), &out)
	return out.String(), err
}

// postHTML mengembalikan isi artikel sebagai HTML, dari format apa pun ia disimpan.
func postHTML(p models.BlogPost) (string, error) {
	if p.Format == models.FormatHTML {
		return p.Content, nil
	}
	return RenderMarkdown(p.Content)
}

func public(p models.BlogPost) (models.PublicPost, error) {
	html, err := postHTML(p)
	out := models.PublicPost{Title: p.Title, Slug: p.Slug, Category: p.Category, HTML: html, CoverURL: p.CoverURL}
	if p.PublishedAt != nil {
		out.PublishedAt = *p.PublishedAt
	}
	return out, err
}

func (b *Blog) Published(ctx context.Context, categories []string) ([]models.PublicPost, error) {
	list, err := b.store.PublishedPosts(ctx, categories)
	if err != nil {
		return nil, err
	}
	out := make([]models.PublicPost, len(list))
	for i, p := range list {
		if out[i], err = public(p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (b *Blog) PublishedBySlug(ctx context.Context, slug string) (models.PublicPost, error) {
	p, err := b.store.PublishedPost(ctx, slug)
	if err != nil {
		return models.PublicPost{}, err
	}
	return public(p)
}

// All mengembalikan daftar artikel tanpa isinya; isi satu artikel diambil lewat Get.
func (b *Blog) All(ctx context.Context) ([]models.BlogPost, error) {
	list, err := b.store.Posts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.BlogPost, len(list)) // Tabel kosong dikirim sebagai [], bukan null.
	for i, p := range list {
		p.Content = ""
		out[i] = p
	}
	return out, nil
}

// Get mengembalikan artikel untuk editor. Artikel Markdown lama dikirim sebagai HTML.
func (b *Blog) Get(ctx context.Context, id string) (models.BlogPost, error) {
	p, err := b.store.Post(ctx, id)
	if err != nil {
		return p, err
	}
	p.Content, err = postHTML(p)
	return p, err
}

// Create dan Update tetap berhasil walau WordPress mati; synced false berarti salinannya belum diperbarui.
func (b *Blog) Create(ctx context.Context, authorID string, in models.BlogInput) (p models.BlogPost, synced bool, err error) {
	if p, err = b.store.CreatePost(ctx, authorID, in); err != nil {
		return p, false, err
	}
	p, synced = b.sync(ctx, p)
	return p, synced, nil
}

func (b *Blog) Update(ctx context.Context, id string, in models.BlogInput) (p models.BlogPost, synced bool, err error) {
	if p, err = b.store.UpdatePost(ctx, id, in); err != nil {
		return p, false, err
	}
	p, synced = b.sync(ctx, p)
	return p, synced, nil
}

func (b *Blog) sync(ctx context.Context, p models.BlogPost) (models.BlogPost, bool) {
	if !b.cms.Enabled() {
		return p, true
	}
	html, err := postHTML(p)
	if err != nil {
		slog.Error("artikel gagal dirender", "post_id", p.ID, "err", err)
		return p, false
	}
	id, err := b.cms.Save(ctx, p, html)
	if err == nil && (p.WPPostID == nil || *p.WPPostID != id) {
		p.WPPostID = &id
		err = b.store.SetWordPressID(ctx, p.ID, id)
	}
	if err != nil {
		slog.Error("artikel belum tersinkron ke WordPress", "post_id", p.ID, "err", err)
	}
	return p, err == nil
}

func (b *Blog) Delete(ctx context.Context, id string) (synced bool, err error) {
	p, err := b.store.DeletePost(ctx, id)
	if err != nil || !b.cms.Enabled() || p.WPPostID == nil {
		return true, err
	}
	if err := b.cms.Delete(ctx, *p.WPPostID); err != nil {
		slog.Error("artikel belum terhapus di WordPress", "wp_post_id", *p.WPPostID, "err", err)
		return false, nil
	}
	return true, nil
}
