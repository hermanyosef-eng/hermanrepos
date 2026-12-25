package services

import (
	"context"

	"lockinspace/space-service/internal/models"
)

// PageStore menyimpan halaman situs. Implementasinya repository.Repo.
type PageStore interface {
	SitePages(ctx context.Context) ([]models.AdminPage, error)
	SitePage(ctx context.Context, slug, locale string) (models.AdminPage, error)
	SaveSitePage(ctx context.Context, slug, userID string, in models.PageInput) (models.AdminPage, error)
}

// Pages mengelola halaman FAQ & Help, About Us, dan Privacy.
type Pages struct {
	store PageStore
	users *Owners
}

func NewPages(store PageStore, users *Owners) *Pages { return &Pages{store, users} }

// Public mengembalikan halaman dalam bahasa yang diminta, atau bahasa cadangannya; lihat Locale di hasilnya.
func (p *Pages) Public(ctx context.Context, slug, locale string) (models.PublicPage, error) {
	page, err := p.store.SitePage(ctx, slug, locale)
	if err != nil {
		return models.PublicPage{}, err
	}
	html, err := RenderMarkdown(page.Content)
	return models.PublicPage{SitePage: page.SitePage, HTML: html}, err
}

func (p *Pages) All(ctx context.Context) ([]models.AdminPage, error) {
	list, err := p.store.SitePages(ctx)
	if err != nil {
		return nil, err
	}
	p.fillNames(ctx, list)
	return list, nil
}

func (p *Pages) Save(ctx context.Context, slug, userID string, in models.PageInput) (models.AdminPage, error) {
	page, err := p.store.SaveSitePage(ctx, slug, userID, in)
	if err != nil {
		return page, err
	}
	list := []models.AdminPage{page}
	p.fillNames(ctx, list)
	return list[0], nil
}

// fillNames membiarkan nama kosong kalau auth-service tidak menjawab; isi halamannya tetap bisa diedit.
func (p *Pages) fillNames(ctx context.Context, list []models.AdminPage) {
	seen := map[string]bool{}
	var ids []string
	for _, page := range list {
		if page.UpdatedBy != nil && !seen[*page.UpdatedBy] {
			seen[*page.UpdatedBy] = true
			ids = append(ids, *page.UpdatedBy)
		}
	}
	names := p.users.Names(ctx, ids)
	for i, page := range list {
		if page.UpdatedBy == nil {
			continue
		}
		if name, ok := names[*page.UpdatedBy]; ok {
			list[i].UpdatedByName = &name
		}
	}
}
