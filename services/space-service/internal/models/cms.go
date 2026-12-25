package models

import (
	"strings"
	"time"
)

// LandingTile adalah satu petak di grid Metro landing page, diatur admin.
type LandingTile struct {
	ID            string `json:"id"`
	SpaceID       string `json:"space_id" binding:"max=36"`
	TitleOverride string `json:"title_override" binding:"max=200"`
	ColSpan       int    `json:"col_span"`
	RowSpan       int    `json:"row_span"`
	OrderIndex    int    `json:"order_index"`
	IsVisible     bool   `json:"is_visible"`
	Space         *Space `json:"space,omitempty"`
}

func (t LandingTile) Validate() []string {
	var errs []string
	if !IsUUID(t.SpaceID) {
		errs = append(errs, "space_id wajib diisi")
	}
	if t.ColSpan < 1 || t.ColSpan > 2 || t.RowSpan < 1 || t.RowSpan > 2 {
		errs = append(errs, "col_span dan row_span harus 1 atau 2")
	}
	return errs
}

// Highlight adalah promo, artikel, atau pengumuman, diatur admin.
type Highlight struct {
	ID          string    `json:"id"`
	Title       string    `json:"title" binding:"max=200"`
	Content     string    `json:"content" binding:"max=5000"`
	BannerURL   string    `json:"banner_url" binding:"max=2048"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *Highlight) Validate() []string {
	var errs []string
	h.Title, h.Content = strings.TrimSpace(h.Title), strings.TrimSpace(h.Content)
	if h.Title == "" || h.Content == "" {
		errs = append(errs, "Judul dan isi wajib diisi")
	}
	if h.BannerURL != "" && !ValidMediaURL(h.BannerURL) {
		errs = append(errs, "URL banner tidak valid")
	}
	return errs
}
