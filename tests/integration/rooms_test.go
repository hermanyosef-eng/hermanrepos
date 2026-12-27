//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func roomBody(name string, price int) map[string]any {
	return map[string]any{"name": name, "category": "podcast", "capacity": 4, "area_sqm": 12.5, "price_per_hour": price}
}

func roomBooking(s space, r room, from, to int) map[string]string {
	body := bookingBody(s, from, to)
	body["room_id"] = r.ID
	return body
}

func TestBookingPerRoom(t *testing.T) {
	owner, customer, other := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{"rooms": []any{roomBody("Room A", 50_000), roomBody("Room B", 80_000)}})
	rooms := get[[]room](t, "/spaces/"+s.ID+"/rooms", "")
	require.Len(t, rooms, 2)
	a, b := rooms[0], rooms[1]
	assert.Equal(t, []string{"Room A", "Room B"}, []string{a.Name, b.Name}, "urutannya tetap")

	// Jam yang sama di dua room berbeda berhasil, di room yang sama ditolak.
	first := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, roomBooking(s, a, 10, 12)))
	assert.EqualValues(t, 116_000, first.Booking.TotalPrice)
	second := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", other.Token, roomBooking(s, b, 10, 12)))
	assert.EqualValues(t, 182_600, second.Booking.TotalPrice)
	assert.Equal(t, "SLOT_TAKEN", call(t, http.StatusConflict, http.MethodPost, "/bookings", other.Token, roomBooking(s, a, 11, 13)).code())
	assert.Equal(t, "ROOM_REQUIRED", call(t, http.StatusUnprocessableEntity, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 15, 16)).code())
	assert.Equal(t, "ROOM_NOT_FOUND", call(t, http.StatusNotFound, http.MethodPost, "/bookings", customer.Token, roomBooking(s, room{ID: owner.User.ID}, 15, 16)).code())

	free := func(r room) (n int) {
		for _, x := range get[struct {
			Slots []struct{ Available bool } `json:"slots"`
		}](t, fmt.Sprintf("/spaces/%s/availability?room_id=%s&date=%s&duration=1", s.ID, r.ID, at(9).Format(time.DateOnly)), "").Slots {
			if x.Available {
				n++
			}
		}
		return n
	}
	assert.Equal(t, []int{10, 10}, []int{free(a), free(b)})
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, roomBooking(s, b, 14, 16))
	assert.Equal(t, []int{10, 8}, []int{free(a), free(b)})

	// Dua request bersamaan untuk room yang sama: tepat satu yang menang.
	settle(t, customer, other)
	for hour := 16; hour < 20; hour++ {
		var wg sync.WaitGroup
		statuses, errs := make([]int, 2), make([]error, 2)
		for i, c := range []account{customer, other} {
			wg.Go(func() {
				statuses[i], _, errs[i] = send(http.MethodPost, gatewayURL+"/api/v1/bookings", c.Token, roomBooking(s, a, hour, hour+1))
			})
		}
		wg.Wait()
		require.NoError(t, errs[0])
		require.NoError(t, errs[1])
		assert.ElementsMatch(t, []int{http.StatusCreated, http.StatusConflict}, statuses)
		settle(t, customer, other)
	}
}

func TestKelolaRoom(t *testing.T) {
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	require.Len(t, s.Rooms, 1, "room default dibuat dari isian space")
	first := s.Rooms[0]
	assert.Equal(t, s.ID, first.ID)
	assert.EqualValues(t, pricePerHour, first.Price)
	assert.Equal(t, "LAST_ROOM", call(t, http.StatusConflict, http.MethodDelete, "/rooms/"+first.ID, owner.Token, nil).code())

	path := "/spaces/" + s.ID + "/rooms"
	call(t, http.StatusUnauthorized, http.MethodPost, path, "", roomBody("Room B", 1))
	call(t, http.StatusUnauthorized, http.MethodDelete, "/rooms/"+first.ID, "", nil)
	call(t, http.StatusForbidden, http.MethodPost, path, register(t, "RENTER").Token, roomBody("Room B", 1))
	call(t, http.StatusNotFound, http.MethodPost, path, other.Token, roomBody("Room B", 1))
	call(t, http.StatusNotFound, http.MethodPatch, "/rooms/"+first.ID, other.Token, map[string]int{"price_per_hour": 1})
	unknown := roomBody("Room B", 1)
	unknown["category"] = "tidak-ada"
	call(t, http.StatusUnprocessableEntity, http.MethodPost, path, owner.Token, unknown)

	b := decode[room](t, call(t, http.StatusCreated, http.MethodPost, path, owner.Token, roomBody("Room B", 60_000)))
	call(t, http.StatusOK, http.MethodPatch, "/rooms/"+b.ID, superadmin(t).Token, map[string]int{"price_per_hour": 70_000})
	price := func() int64 {
		return get[struct {
			Price int64 `json:"price_per_hour"`
		}](t, "/spaces/"+s.Slug, "").Price
	}
	assert.EqualValues(t, 70_000, price(), "harga space mengikuti room termurah")

	call(t, http.StatusOK, http.MethodDelete, "/rooms/"+b.ID, owner.Token, nil)
	assert.EqualValues(t, pricePerHour, price())
	assert.Len(t, get[[]room](t, path, ""), 1)
	assert.Len(t, get[[]room](t, "/provider"+path, owner.Token), 2)
	customer := register(t, "RENTER")
	assert.Equal(t, "ROOM_NOT_FOUND", call(t, http.StatusNotFound, http.MethodPost, "/bookings", customer.Token, roomBooking(s, b, 10, 11)).code())
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 11)) // satu room aktif, room_id boleh kosong
}

func TestCountryLock(t *testing.T) {
	// Space owner Indonesia: banyak space di Indonesia, tidak satu pun di luar negeri.
	owner := register(t, "PROVIDER")
	newSpace(t, owner, 0)
	assert.Len(t, newSpace(t, owner, 0).Rooms, 1)
	for _, country := range []string{"AU", "JP"} {
		for _, path := range []string{"/spaces", "/provider/spaces"} {
			assert.Equal(t, "COUNTRY_LOCKED", call(t, http.StatusForbidden, http.MethodPost, path, owner.Token, map[string]string{"country": country}).code())
		}
	}

	// Akun, telepon, dan dokumen harus dari negara yang sama.
	japan := register(t, "RENTER")
	call(t, http.StatusBadRequest, http.MethodPatch, "/users/me", japan.Token, map[string]string{"registered_country": "JP", "phone": "+62 812 3456 7890"})
	call(t, http.StatusOK, http.MethodPatch, "/users/me", japan.Token, map[string]string{"registered_country": "JP", "phone": "090-1234-5678", "location": "Tokyo"})
	type me struct {
		Phone   string `json:"phone"`
		Country string `json:"registered_country"`
	}
	assert.Equal(t, me{"+819012345678", "JP"}, get[me](t, "/users/me", japan.Token))
	body := kycBody(t, japan)
	delete(body, "phone")
	call(t, http.StatusBadRequest, http.MethodPost, "/kyc/submit", japan.Token, body) // KTP di akun Jepang
	body["country"], body["document_type"], body["id_number"] = "JP", "MY_NUMBER", "123456789012"
	body["phone"] = "+62 812 3456 7890"
	call(t, http.StatusBadRequest, http.MethodPost, "/kyc/submit", japan.Token, body)
	delete(body, "phone")
	call(t, http.StatusCreated, http.MethodPost, "/kyc/submit", japan.Token, body)
	call(t, http.StatusBadRequest, http.MethodPatch, "/users/me", japan.Token, map[string]string{"registered_country": "ID", "phone": "0812 3456 7890"})

	verifyOTP(t, japan, "email", japan.User.Email)
	verifyOTP(t, japan, "whatsapp", "+819012345678")
	brand := map[string]string{"owner_display_name": "Studio Shibuya"}
	bad := map[string]string{"owner_display_name": "Studio Shibuya", "phone": "+62 812 3456 7890"}
	call(t, http.StatusBadRequest, http.MethodPost, "/users/me/become-spaceowner", japan.Token, bad)
	upgraded := decode[account](t, call(t, http.StatusOK, http.MethodPost, "/users/me/become-spaceowner", japan.Token, brand))
	call(t, http.StatusForbidden, http.MethodPost, "/spaces", upgraded.Token, map[string]string{"country": "ID"})
	newSpace(t, upgraded, 0, map[string]any{"country": "JP", "province_state": "東京都", "regency_district": "渋谷区", "postal_code": "150-0001"})
}
