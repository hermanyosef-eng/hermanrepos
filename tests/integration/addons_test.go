//go:build integration

package integration

import (
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type addonBooking struct {
	Booking struct {
		ID          string `json:"id"`
		Total       int64  `json:"total_price"`
		AddonAmount int64  `json:"addon_amount"`
		Addons      []struct {
			Name     string `json:"name"`
			Quantity int    `json:"quantity"`
			Amount   int64  `json:"amount"`
		} `json:"addons"`
	} `json:"booking"`
	PaymentURL string `json:"payment_url"`
}

func newAddon(t *testing.T, owner account, name, kind, unit string, price int64, venue bool) string {
	t.Helper()
	return decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/provider/addons", owner.Token, map[string]any{
		"name": name, "category": "other", "addon_type": kind, "pricing_unit": unit, "currency": "IDR", "base_price": price, "pay_at_venue": venue,
	})).ID
}

func withAddons(s space, from, to int, addons map[string]int) map[string]any {
	body := map[string]any{}
	for k, v := range bookingBody(s, from, to) {
		body[k] = v
	}
	items := []map[string]any{}
	for id, n := range addons {
		items = append(items, map[string]any{"addon_id": id, "quantity": n})
	}
	body["addons"] = items
	return body
}

func TestAddon(t *testing.T) {
	owner, other, customer, second := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{"cancel_free_days_before": 3, "late_cancel_penalty_percent": 40})
	amp := newAddon(t, owner, "Ampli", "rent", "per_hour", 20_000, false)
	coffee := newAddon(t, owner, "Kopi", "buy", "per_item", 10_000, false)
	menu := newAddon(t, owner, "Nasi goreng", "buy", "per_item", 30_000, true)

	// Owner lain tidak bisa melihat, mengubah, atau menautkan item ini.
	assert.Empty(t, get[[]struct{ ID string }](t, "/provider/addons", other.Token))
	call(t, http.StatusNotFound, http.MethodPatch, "/provider/addons/"+amp, other.Token, map[string]any{"base_price": 1})
	link := map[string]any{"items": []map[string]any{{"addon_id": amp, "stock_qty": 1}, {"addon_id": coffee, "stock_qty": 3}, {"addon_id": menu}}}
	call(t, http.StatusNotFound, http.MethodPut, "/provider/spaces/"+s.ID+"/addons", other.Token, link)
	call(t, http.StatusOK, http.MethodPut, "/provider/spaces/"+s.ID+"/addons", owner.Token, link)
	assert.Len(t, get[[]struct{ Name string }](t, "/spaces/"+s.ID+"/addons", ""), 3, "menu publik memuat item bayar di lokasi")

	// Item bayar di lokasi hanya menu.
	assert.Equal(t, "ADDON_UNAVAILABLE", call(t, 422, http.MethodPost, "/bookings", customer.Token, withAddons(s, 9, 11, map[string]int{menu: 1})).code())

	b := decode[addonBooking](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, withAddons(s, 9, 11, map[string]int{amp: 1, coffee: 2})))
	assert.Equal(t, int64(60_000), b.Booking.AddonAmount) // ampli 2 jam + 2 kopi
	assert.Equal(t, int64(260_000*111/100+5000), b.Booking.Total)
	require.Len(t, b.Booking.Addons, 2)
	pay(t, b.PaymentURL, "success")

	// Dua pemesan berebut kopi terakhir.
	var wg sync.WaitGroup
	var mu sync.Mutex
	statuses := map[int]int{}
	for hour, who := range map[int]account{13: customer, 15: second} {
		wg.Go(func() {
			status, _, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings", who.Token, withAddons(s, hour, hour+1, map[string]int{coffee: 1}))
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			statuses[status]++
		})
	}
	wg.Wait()
	assert.Equal(t, map[int]int{201: 1, 422: 1}, statuses)

	// Denda terlambat juga kena add-on: 40% dari sewa 200.000 + add-on 60.000.
	var quote *settlement
	for _, x := range get[[]changeable](t, "/bookings/me", customer.Token) {
		if x.ID == b.Booking.ID {
			quote = x.Quote
		}
	}
	require.NotNil(t, quote)
	assert.Equal(t, settlement{104_000, 156_000 + 28_600, 5000, 28_600}, *quote)

	// Voucher owner berhadiah item: harganya nol, dan hanya berlaku untuk space-nya.
	call(t, http.StatusOK, http.MethodPut, "/provider/spaces/"+s.ID+"/addons", owner.Token,
		map[string]any{"items": []map[string]any{{"addon_id": coffee}}})
	call(t, http.StatusCreated, http.MethodPost, "/owner/vouchers", owner.Token, map[string]any{"code": "KOPIGRATIS", "name": "Gratis kopi", "space_id": s.ID, "discount_percent": 0, "free_addon_id": coffee})
	body := withAddons(s, 17, 19, nil)
	body["voucher_code"] = "KOPIGRATIS"
	free := decode[addonBooking](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", second.Token, body))
	assert.Equal(t, paid(2), free.Booking.Total)
	require.Len(t, free.Booking.Addons, 1)
	assert.Zero(t, free.Booking.Addons[0].Amount)
}

// Pesanan susulan dibayar terpisah, dilebur ke booking, dan bisa ditolak owner dengan refund penuh.
func TestPesananSusulan(t *testing.T) {
	owner, customer, other := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	coffee := newAddon(t, owner, "Teh", "buy", "per_item", 10_000, false)
	call(t, http.StatusOK, http.MethodPut, "/provider/spaces/"+s.ID+"/addons", owner.Token, map[string]any{"items": []map[string]any{{"addon_id": coffee, "stock_qty": 5}}})
	id := confirmedBooking(t, customer, s, 9, 11)
	order := map[string]any{"addons": []map[string]any{{"addon_id": coffee, "quantity": 3}}, "payment_method": "qris"}

	call(t, http.StatusNotFound, http.MethodPost, "/bookings/"+id+"/orders", other.Token, order)
	type charge struct {
		ID, Status string
		Total      int64
		PaymentURL string `json:"payment_url"`
	}
	c := decode[charge](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/orders", customer.Token, order))
	assert.Equal(t, int64(33_300), c.Total) // 30.000 + PPN 11%, tanpa biaya admin kedua
	// Stok yang sedang ditagih sudah tertahan.
	assert.Equal(t, "ADDON_STOCK", call(t, 422, http.MethodPost, "/bookings/"+id+"/orders", customer.Token,
		map[string]any{"addons": []map[string]any{{"addon_id": coffee, "quantity": 3}}}).code())
	pay(t, c.PaymentURL, "success")
	assert.Equal(t, paid(2)+33_300, mine(t, customer, id).Total)

	queue := get[[]charge](t, "/owner/orders", owner.Token)
	require.Len(t, queue, 1)
	call(t, http.StatusOK, http.MethodPost, "/owner/orders/"+c.ID+"/reject", owner.Token, nil)
	call(t, http.StatusConflict, http.MethodPost, "/owner/orders/"+c.ID+"/reject", owner.Token, nil)
	assert.Equal(t, paid(2), mine(t, customer, id).Total)
	assert.Equal(t, []money{{"IDR", 33_300}}, get[balance](t, "/users/me/balance", customer.Token).Balances)
}

func TestJumlahItemKatalog(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{})
	snack := decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/provider/addons", owner.Token, map[string]any{
		"name": "Snack box", "category": "food_beverage", "addon_type": "buy", "pricing_unit": "per_booking", "currency": "IDR", "base_price": 20_000, "stock_qty": 3,
	})).ID
	canteen := decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/provider/addons", owner.Token, map[string]any{
		"name": "Es teh kantin", "category": "food_beverage", "addon_type": "buy", "pricing_unit": "per_item", "currency": "IDR", "base_price": 5_000, "stock_qty": 12, "pay_at_venue": true,
	})).ID
	call(t, http.StatusOK, http.MethodPut, "/provider/spaces/"+s.ID+"/addons", owner.Token, map[string]any{"items": []map[string]any{{"addon_id": snack}, {"addon_id": canteen}}})

	menu := get[[]struct {
		Stock *int `json:"stock_qty"`
	}](t, "/spaces/"+s.ID+"/addons", "")
	require.Len(t, menu, 2) // urut nama: Es teh kantin, Snack box
	require.NotNil(t, menu[0].Stock, "jumlah item bayar di lokasi tampil, diambil dari katalog")
	assert.Equal(t, 12, *menu[0].Stock)
	assert.Nil(t, menu[1].Stock, "stok item yang dibayar lewat sistem tidak dibuka ke publik")

	assert.Equal(t, "ADDON_STOCK", call(t, 422, http.MethodPost, "/bookings", customer.Token, withAddons(s, 9, 10, map[string]int{snack: 4})).code())
	b := decode[addonBooking](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, withAddons(s, 9, 10, map[string]int{snack: 2})))
	assert.Equal(t, int64(40_000), b.Booking.AddonAmount, "item per booking bisa lebih dari satu")
}
