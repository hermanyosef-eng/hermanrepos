//go:build integration

package integration

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type settlement struct {
	Penalty  int64 `json:"cancel_penalty_amount"`
	Refund   int64 `json:"refund_amount"`
	AdminFee int64 `json:"admin_fee_amount"`
	Tax      int64 `json:"tax_amount"`
}

type changeable struct {
	ID              string      `json:"id"`
	Status          string      `json:"status"`
	Start           time.Time   `json:"start_time"`
	End             time.Time   `json:"end_time"`
	Total           int64       `json:"total_price"`
	RescheduleCount int         `json:"reschedule_count"`
	RequestedStart  *time.Time  `json:"reschedule_requested_start"`
	CanReschedule   bool        `json:"can_reschedule"`
	Quote           *settlement `json:"cancel_quote"`
}

func mine(t *testing.T, customer account, id string) changeable {
	t.Helper()
	for _, b := range get[[]changeable](t, "/bookings/me", customer.Token) {
		if b.ID == id {
			return b
		}
	}
	require.Fail(t, "booking tidak ada", id)
	return changeable{}
}

func moveTo(hour int) map[string]string { return map[string]string{"start_time": at(hour).Format(time.RFC3339)} }

func TestBookingPalingCepatBesok(t *testing.T) {
	s, customer := newSpace(t, register(t, "PROVIDER"), 0, map[string]any{"operating_hours": allDay()}), register(t, "RENTER")
	today := bookingBody(s, 23, 24)
	for _, k := range []string{"start_time", "end_time"} {
		x, err := time.Parse(time.RFC3339, today[k])
		require.NoError(t, err)
		today[k] = x.AddDate(0, 0, -2).Format(time.RFC3339)
	}
	assert.Equal(t, "BOOKING_TOO_SOON", call(t, http.StatusBadRequest, http.MethodPost, "/bookings", customer.Token, today).code())
	date := at(9).AddDate(0, 0, -2).Format(time.DateOnly)
	for _, x := range get[[]space](t, "/spaces?date="+date, "") {
		assert.NotEqual(t, s.ID, x.ID, "pencarian untuk hari ini kosong")
	}
}

func TestRescheduleAtomik(t *testing.T) {
	owner, first, second := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 30)
	a, b := confirmedBooking(t, first, s, 9, 11), confirmedBooking(t, second, s, 12, 14)
	require.True(t, mine(t, first, a).CanReschedule)

	// Bergeser satu jam menimpa jadwalnya sendiri boleh, tetapi tetap menghormati jeda ke booking lain.
	assert.Equal(t, "SLOT_TAKEN", call(t, http.StatusConflict, http.MethodPost, "/bookings/"+a+"/reschedule", first.Token, moveTo(10)).code())
	assert.Equal(t, "SLOT_TAKEN", call(t, http.StatusConflict, http.MethodPost, "/bookings/"+a+"/reschedule", first.Token, moveTo(13)).code())
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+b+"/reschedule", second.Token, moveTo(13))
	call(t, http.StatusNotFound, http.MethodPost, "/bookings/"+a+"/reschedule", second.Token, moveTo(17))

	// Dua customer berebut slot yang sama.
	var wg sync.WaitGroup
	var mu sync.Mutex
	statuses := map[int]int{}
	for id, who := range map[string]account{a: first, b: second} {
		wg.Go(func() {
			status, _, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings/"+id+"/reschedule", who.Token, moveTo(18))
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			statuses[status]++
		})
	}
	wg.Wait()
	assert.Equal(t, map[int]int{200: 1, 409: 1}, statuses)

	winner, loser := mine(t, first, a), mine(t, second, b)
	if winner.Start.Equal(at(18)) {
		call(t, http.StatusCreated, http.MethodPost, "/bookings", second.Token, bookingBody(s, 9, 10)) // jadwal lamanya kosong lagi
	} else {
		winner, loser = loser, winner
	}
	assert.True(t, winner.Start.Equal(at(18)) && winner.End.Equal(at(20)))
	assert.True(t, winner.RequestedStart.Equal(at(18)))
	assert.Equal(t, []any{"CONFIRMED", paid(2)}, []any{winner.Status, winner.Total})
	assert.False(t, loser.Start.Equal(at(18)))
}

// Jadwalnya H-2. Space pertama bebas denda sampai H-1, space kedua sampai H-3 dengan denda 40%.
func TestBatalDanDenda(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	loose := newSpace(t, owner, 0, map[string]any{"cancel_free_days_before": 1, "late_cancel_penalty_percent": 100})
	strict := newSpace(t, owner, 0, map[string]any{"cancel_free_days_before": 3, "late_cancel_penalty_percent": 40})
	free, late := confirmedBooking(t, customer, loose, 10, 12), confirmedBooking(t, customer, strict, 10, 12)

	// Mengubah kebijakan setelah booking dibayar tidak mengubah dendanya.
	call(t, http.StatusOK, http.MethodPatch, "/spaces/"+strict.ID, owner.Token, map[string]any{"late_cancel_penalty_percent": 100})
	assert.Equal(t, settlement{0, 200_000, 5000, 22_000}, *mine(t, customer, free).Quote)
	assert.Equal(t, settlement{80_000, 120_000, 5000, 22_000}, *mine(t, customer, late).Quote)

	call(t, http.StatusNotFound, http.MethodPost, "/bookings/"+late+"/cancel", register(t, "RENTER").Token, map[string]any{})
	assert.Equal(t, "BOOKING_CHANGED", call(t, http.StatusConflict, http.MethodPost, "/bookings/"+late+"/cancel", customer.Token, map[string]any{"refund_amount": 200_000}).code())

	var wg sync.WaitGroup
	var mu sync.Mutex
	statuses := map[int]int{}
	for range 5 { // Klik berulang hanya membatalkan dan mengembalikan uang satu kali.
		wg.Go(func() {
			status, _, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings/"+late+"/cancel", customer.Token, map[string]any{"refund_amount": 120_000})
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			statuses[status]++
		})
	}
	wg.Wait()
	assert.Equal(t, map[int]int{200: 1, 409: 4}, statuses)
	assert.Equal(t, []money{{"IDR", 120_000}}, get[balance](t, "/users/me/balance", customer.Token).Balances)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+free+"/cancel", customer.Token, map[string]any{})
	assert.Equal(t, []money{{"IDR", 320_000}}, get[balance](t, "/users/me/balance", customer.Token).Balances)
	assert.Nil(t, mine(t, customer, late).Quote)

	f := get[finance](t, "/owner/finance", owner.Token)
	assert.EqualValues(t, 80_000, f.total("IDR").TotalRevenue, "denda seluruhnya milik owner")
	assert.EqualValues(t, 320_000, f.total("IDR").TotalRefunded)
	r := get[report](t, "/owner/reports/finance", owner.Token)
	require.Len(t, r.Totals, 1)
	assert.Equal(t, []int64{0, 0, 80_000, 10_000, 44_000}, []int64{r.Totals[0].Subtotal, r.Totals[0].Commission, r.Totals[0].Net, r.Totals[0].AdminFee, r.Totals[0].Tax})
	assert.Contains(t, download(t, 200, "/owner/reports/finance?format=csv&lang=id", owner.Token), "Dibatalkan dengan denda")
	assert.True(t, strings.HasPrefix(download(t, 200, "/bookings/"+late+"/receipt?lang=id", customer.Token), "%PDF-"))
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(strict, 10, 12)) // slotnya lepas
}

func TestBatalSaatAdaPermintaanLain(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	fromOwner, own := confirmedBooking(t, customer, s, 10, 11), confirmedBooking(t, customer, s, 12, 13)
	reason := map[string]string{"reason": "Atap bocor"}
	c := decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+fromOwner+"/cancel-request", owner.Token, reason))
	for _, x := range []string{"cancel", "reschedule"} { // Permintaan owner tanpa denda, jadi dijawab dulu.
		assert.Equal(t, "ALREADY_PENDING", call(t, http.StatusConflict, http.MethodPost, "/bookings/"+fromOwner+"/"+x, customer.Token, moveTo(17)).code())
	}
	call(t, http.StatusOK, http.MethodPost, "/cancellations/"+c.ID+"/respond", customer.Token, map[string]string{"action": "approve"})
	assert.Equal(t, []money{{"IDR", refund(1)}}, get[balance](t, "/users/me/balance", customer.Token).Balances)

	c = decode[cancellation](t, call(t, http.StatusCreated, http.MethodPost, "/bookings/"+own+"/cancel-request", customer.Token, reason))
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+own+"/cancel", customer.Token, map[string]any{})
	call(t, http.StatusConflict, http.MethodPost, "/cancellations/"+c.ID+"/respond", owner.Token, map[string]string{"action": "approve"})
	assert.Equal(t, []money{{"IDR", refund(1) + 50_000}}, get[balance](t, "/users/me/balance", customer.Token).Balances, "denda bawaan 50%")
}

func TestFeedKalender(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	kept, gone := confirmedBooking(t, customer, s, 10, 12), confirmedBooking(t, customer, s, 14, 15)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+gone+"/cancel", customer.Token, map[string]any{})
	room := get[[]struct{ ID string }](t, "/provider/spaces/"+s.ID+"/rooms", owner.Token)[0].ID

	path := "/rooms/" + room + "/calendar-token"
	call(t, http.StatusUnauthorized, http.MethodPost, path, "", map[string]any{})
	call(t, http.StatusNotFound, http.MethodPost, path, register(t, "PROVIDER").Token, map[string]any{})
	token := func(rotate bool) string {
		return decode[struct{ Token string }](t, call(t, http.StatusOK, http.MethodPost, path, owner.Token, map[string]any{"rotate": rotate})).Token
	}
	feed := "/rooms/" + room + "/calendar.ics?token="
	download(t, 404, feed, "")
	key := token(false)
	assert.Len(t, key, 64)
	assert.Equal(t, key, token(false), "URL yang sudah ditempel tetap berlaku")
	body := download(t, 200, feed+key, "")
	assert.True(t, strings.HasPrefix(body, "BEGIN:VCALENDAR\r\n"))
	assert.Contains(t, body, "UID:"+kept+"@lockinspace")
	assert.Contains(t, body, "DTSTART:"+at(10).UTC().Format("20060102T150405Z"))
	assert.NotContains(t, body, gone)
	assert.Contains(t, body, "LOCATION:Jl. Uji 1\\, Bandung")
	for _, wrong := range []string{"", "salah", strings.ToUpper(key), key[:63]} {
		download(t, 404, feed+wrong, "")
	}
	next := token(true)
	download(t, 404, feed+key, "")
	download(t, 200, feed+next, "")
	for _, p := range []string{"/spaces/" + s.Slug, "/spaces/" + s.ID + "/rooms"} {
		assert.NotContains(t, string(call(t, 200, http.MethodGet, p, "", nil).Data), next, "kuncinya tidak ikut di data publik")
	}

	download(t, 200, "/bookings/"+kept+"/calendar.ics", customer.Token)
	download(t, 200, "/bookings/"+kept+"/calendar.ics", owner.Token)
	download(t, 404, "/bookings/"+kept+"/calendar.ics", register(t, "RENTER").Token)
}
