//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type promo struct {
	Code   string `json:"code"`
	Spaces []struct {
		ID   string `json:"id"`
		City string `json:"city"`
	} `json:"spaces"`
}

func (p promo) has(spaceID string) bool {
	for _, s := range p.Spaces {
		if s.ID == spaceID {
			return true
		}
	}
	return false
}

func codes(list []promo) (out []string) {
	for _, p := range list {
		out = append(out, p.Code)
	}
	return out
}

func TestPromoPublikDanSimpanan(t *testing.T) {
	admin, owner, customer := superadmin(t), register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	newVoucher(t, "/owner/vouchers", owner.Token, map[string]any{"code": "RAHASIA10", "space_id": s.ID})
	newVoucher(t, "/owner/vouchers", owner.Token, map[string]any{"code": "PAJANG15", "space_id": s.ID, "is_public": true,
		"description": "Untuk sesi sore", "starts_at": time.Now().Add(-time.Hour)})

	// Tanpa login: hanya yang publik, lengkap dengan space-nya.
	list := get[[]promo](t, "/promos", "")
	assert.Contains(t, codes(list), "PAJANG15")
	assert.NotContains(t, codes(list), "RAHASIA10")
	detail := get[promo](t, "/promos/pajang15", "")
	require.True(t, detail.has(s.ID))
	call(t, 404, http.MethodGet, "/promos/RAHASIA10", "", nil)

	// Teks publik milik owner tidak boleh memuat kontak, dan voucher platform publik wajib dibatasi.
	call(t, 422, http.MethodPost, "/owner/vouchers", owner.Token, map[string]any{"code": "KONTAK", "name": "Chat 0812 3456 7890", "discount_percent": 5})
	call(t, 422, http.MethodPost, "/admin/vouchers", admin.Token, map[string]any{"code": "TANPABATAS", "name": "x", "discount_percent": 5, "is_public": true})

	// Syarat hari, jam, durasi, dan room ditegakkan saat harga dihitung. Booking uji selalu memakai jam yang diberikan.
	start, err := time.Parse(time.RFC3339, bookingBody(s, 9, 11)["start_time"])
	require.NoError(t, err)
	day := int(start.Weekday())
	newVoucher(t, "/owner/vouchers", owner.Token, map[string]any{"code": "BERSYARAT", "space_id": s.ID, "is_public": true,
		"windows": []map[string]any{{"days": []int{day}, "from": "09:00", "to": "12:00"}}, "min_hours": 2})
	newVoucher(t, "/owner/vouchers", owner.Token, map[string]any{"code": "LAINHARI", "space_id": s.ID, "windows": []map[string]any{{"days": []int{(day + 1) % 7}, "from": "00:00", "to": "00:00"}}})
	quote := func(want, from, to int, code string) string {
		return call(t, want, http.MethodPost, "/bookings/calculate", "", withVoucher(s, from, to, code)).code()
	}
	quote(200, 9, 11, "BERSYARAT")
	assert.Equal(t, "VOUCHER_DAY", quote(422, 9, 11, "LAINHARI"))
	assert.Equal(t, "VOUCHER_HOURS", quote(422, 11, 13, "BERSYARAT"))
	call(t, 422, http.MethodPost, "/owner/vouchers", owner.Token, map[string]any{"code": "ROOMLAIN", "name": "x", "discount_percent": 5,
		"space_id": s.ID, "room_ids": []string{"00000000-0000-4000-8000-000000000009"}})
	assert.Equal(t, "09:00", get[struct {
		Windows []struct {
			From string `json:"from"`
		} `json:"windows"`
	}](t, "/promos/BERSYARAT", "").Windows[0].From)

	// Kode: dicek saat diketik, atau dibuatkan sistem.
	type check struct {
		Code      string `json:"code"`
		Available bool   `json:"available"`
	}
	assert.False(t, get[check](t, "/owner/vouchers/code?code=rahasia10", owner.Token).Available)
	assert.True(t, get[check](t, "/admin/vouchers/code?code=BELUMADA", admin.Token).Available)
	made := get[check](t, "/owner/vouchers/code", owner.Token)
	assert.Regexp(t, `^[A-Z2-7]{8}$`, made.Code)
	assert.True(t, made.Available)
	call(t, 403, http.MethodGet, "/owner/vouchers/code", customer.Token, nil)

	// Simpan: hanya voucher publik, aman diulang, dan hanya terlihat oleh pemiliknya.
	call(t, http.StatusUnauthorized, http.MethodPut, "/vouchers/saved/PAJANG15", "", nil)
	call(t, 404, http.MethodPut, "/vouchers/saved/RAHASIA10", customer.Token, nil)
	call(t, 200, http.MethodPut, "/vouchers/saved/PAJANG15", customer.Token, nil)
	call(t, 200, http.MethodPut, "/vouchers/saved/pajang15", customer.Token, nil)
	assert.Equal(t, []string{"PAJANG15"}, codes(get[[]promo](t, "/vouchers/saved?space_id="+s.ID, customer.Token)))
	assert.Empty(t, get[[]promo](t, "/vouchers/saved", register(t, "RENTER").Token))
	other := newSpace(t, register(t, "PROVIDER"), 0)
	assert.Empty(t, get[[]promo](t, "/vouchers/saved?space_id="+other.ID, customer.Token), "tidak berlaku di space lain")

	call(t, 200, http.MethodDelete, "/vouchers/saved/PAJANG15", customer.Token, nil)
	assert.Empty(t, get[[]promo](t, "/vouchers/saved", customer.Token))
}
