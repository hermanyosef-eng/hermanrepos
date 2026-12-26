package models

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
