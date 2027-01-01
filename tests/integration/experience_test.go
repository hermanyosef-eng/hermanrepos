//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type experience struct {
	ID, Slug, Status, Title string
	Slots                   []experienceSlot
}

type experienceSlot struct {
	ID       string `json:"id"`
	Date     string `json:"slot_date"`
	Mode     string `json:"booking_mode"`
	Status   string `json:"status"`
	Capacity int    `json:"capacity"`
	Booked   int    `json:"booked_count"`
}

type experienceBooking struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Base   int64  `json:"base_amount"`
	Fee    int64  `json:"platform_fee"`
	Tax    int64  `json:"tax_amount"`
	Total  int64  `json:"total_amount"`
	URL      string `json:"payment_url"`
	Refunded bool   `json:"refunded"`
}

func TestAlurExperienceDariDrafSampaiPenuh(t *testing.T) {
	admin, host, guest, other := superadmin(t), register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	input := map[string]any{
		"title": "Jalan Pagi Kota Tua " + host.User.ID[:6], "summary": "Menyusuri kota tua bersama pemandu lokal.",
		"description": "Dua jam berjalan kaki melewati gedung-gedung lama sambil bercerita.", "city": "Jakarta", "category": "walking-tour",
		"duration_minutes": 120, "meeting_point_text": "Depan Museum Fatahillah", "max_group_size": 4,
		"open_price_per_person": 100000, "private_price_per_group": 500000, "included_items": []string{"Air minum"},
		"itinerary": []map[string]any{{"time_label": "00:00", "title": "Kumpul"}, {"time_label": "01:00", "title": "Pelabuhan"}},
	}
	call(t, http.StatusUnauthorized, http.MethodPost, "/host/experiences", "", input)
	call(t, http.StatusForbidden, http.MethodPost, "/host/experiences", guest.Token, input)
	e := decode[experience](t, call(t, http.StatusCreated, http.MethodPost, "/host/experiences", host.Token, input))
	assert.Equal(t, "DRAFT", e.Status)
	call(t, http.StatusNotFound, http.MethodGet, "/experiences/"+e.Slug, "", nil)
	// Tanpa foto sampul belum bisa diajukan.
	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/host/experiences/"+e.ID+"/submit", host.Token, nil)
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 1<<10)...)
	status, up := uploadFile(t, gatewayURL, "/provider/media", host.Token, "foto.png", png)
	require.Less(t, status, 300, up.Message)
	input["cover_image_url"] = decode[struct{ URL string }](t, up).URL
	call(t, http.StatusOK, http.MethodPut, "/host/experiences/"+e.ID, host.Token, input)
	call(t, http.StatusOK, http.MethodPost, "/host/experiences/"+e.ID+"/submit", host.Token, nil)
	call(t, http.StatusConflict, http.MethodPut, "/host/experiences/"+e.ID, host.Token, input)
	call(t, http.StatusOK, http.MethodPost, "/admin/experiences/"+e.ID+"/approve", admin.Token, nil)

	day := time.Now().AddDate(0, 0, 10).Format(time.DateOnly)
	slots := "/host/experiences/" + e.ID + "/slots"
	call(t, http.StatusNotFound, http.MethodPost, slots, register(t, "PROVIDER").Token, map[string]any{"booking_mode": "OPEN", "start_time": "09:00", "dates": []string{day}})
	call(t, http.StatusCreated, http.MethodPost, slots, host.Token, map[string]any{"booking_mode": "OPEN", "start_time": "09:00", "dates": []string{day}})
	call(t, http.StatusCreated, http.MethodPost, slots, host.Token, map[string]any{"booking_mode": "PRIVATE", "start_time": "14:00", "dates": []string{day}})

	month := get[[]experienceSlot](t, "/experiences/"+e.Slug+"/slots?month="+day[:7], "")
	require.Len(t, month, 2)
	open, private := month[0], month[1]
	assert.Equal(t, 4, open.Capacity)

	quote := get[struct{ Price experienceBooking }](t, "/experience-slots/"+open.ID+"/quote?guests=3", "").Price
	assert.EqualValues(t, 300000, quote.Base)
	assert.Equal(t, quote.Base+quote.Fee+quote.Tax, quote.Total)

	book := func(want int, a account, slot string, guests int) envelope {
		return call(t, want, http.MethodPost, "/experiences/bookings", a.Token, map[string]any{"slot_id": slot, "guests_count": guests, "payment_method": "qris"})
	}
	first := decode[experienceBooking](t, book(http.StatusCreated, guest, open.ID, 3))
	assert.Equal(t, "PENDING_PAYMENT", first.Status)
	assert.Equal(t, quote.Total, first.Total)
	book(http.StatusConflict, other, open.ID, 2) // sisa satu kursi
	book(http.StatusCreated, other, open.ID, 1)
	book(http.StatusCreated, other, private.ID, 2)
	book(http.StatusConflict, guest, private.ID, 1)

	public := get[[]experienceSlot](t, "/experiences/"+e.Slug+"/slots?month="+day[:7], "")
	assert.Empty(t, public, "kedua jadwal sudah penuh")

	pay(t, first.URL, "success")
	paid := func() experienceBooking {
		for _, b := range get[[]experienceBooking](t, "/my-experiences", guest.Token) {
			if b.ID == first.ID {
				return b
			}
		}
		return experienceBooking{}
	}
	require.Eventually(t, func() bool { return paid().Status == "PAID" }, 10*time.Second, 200*time.Millisecond)

	// Host membatalkan jadwal: pesanannya ikut batal, yang sudah lunas di-refund.
	call(t, http.StatusOK, http.MethodPost, "/host/experience-slots/"+open.ID+"/cancel", host.Token, nil)
	assert.Equal(t, "CANCELLED", paid().Status)
	assert.True(t, paid().Refunded)
}
