package models

import "context"

// PageSize: isi satu halaman daftar yang dibagi per halaman.
const PageSize = 20

// PagerKey: kunci gin.Context tempat handler menitipkan *Pager.
const PagerKey = "pager"

// Pager diminta lewat ?page. Repository membacanya dari context, mengambil satu halaman, dan mengisi Total.
// Tanpa Pager daftarnya utuh sampai batas bawaannya, seperti yang dipakai pemanggil di dalam service.
type Pager struct{ Page, Total int }

func PagerFrom(ctx context.Context) *Pager {
	p, _ := ctx.Value(PagerKey).(*Pager)
	return p
}

func (p *Pager) Offset() int { return (p.Page - 1) * PageSize }
