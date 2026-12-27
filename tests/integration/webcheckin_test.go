//go:build integration

package integration

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type checkinSettings struct {
	Code        string `json:"checkin_code"`
	PINSet      bool   `json:"staff_pin_set"`
	CustomerURL string `json:"customer_url"`
	StaffURL    string `json:"staff_url"`
}

type staffDay struct {
	SpaceTitle string `json:"space_title"`
	Bookings   []struct {
		ID       string `json:"id"`
		Room     string `json:"room_name"`
		Customer string `json:"customer_display_name"`
		Status   string `json:"status"`
	} `json:"bookings"`
}

// startsIn memindahkan booking dua jam, karena booking baru paling cepat untuk besok.
func startsIn(t *testing.T, id string, minutes int) {
	t.Helper()
	bookingSQL(t, `UPDATE bookings SET start_time = date_trunc('minute', now()) + $2 * interval '1 minute',
		end_time = date_trunc('minute', now()) + ($2 + 120) * interval '1 minute' WHERE id = $1`, id, minutes)
}

func TestCheckinLewatWeb(t *testing.T) {
	owner, other, customer, stranger := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s, foreign := newSpace(t, owner, 0), newSpace(t, other, 0)
	base := "/owner/spaces/" + s.ID
	call(t, http.StatusNotFound, http.MethodGet, base+"/checkin-settings", other.Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, base+"/checkin-settings", "", nil)
	set := get[checkinSettings](t, base+"/checkin-settings", owner.Token)
	assert.Regexp(t, `^[0-9a-f]{12}$`, set.Code)
	assert.Equal(t, "http://app.test/checkin/"+set.Code, set.CustomerURL)
	assert.Regexp(t, `^http://app\.test/staff/checkin/[0-9a-f]{32}$`, set.StaffURL, "kode portal staf berbeda dari kode di poster")
	assert.False(t, set.PINSet)
	assert.NotEqual(t, set.Code, get[checkinSettings](t, "/owner/spaces/"+foreign.ID+"/checkin-settings", other.Token).Code)

	mineID, otherID := confirmedBooking(t, customer, s, 9, 11), confirmedBooking(t, stranger, s, 13, 15)
	elsewhere := confirmedBooking(t, stranger, foreign, 9, 11)

	// Customer scan QR.
	scan := "/checkin/" + set.Code
	call(t, http.StatusUnauthorized, http.MethodPost, scan, "", nil)
	assert.Equal(t, "CHECKIN_NO_BOOKING", call(t, http.StatusNotFound, http.MethodPost, scan, customer.Token, nil).code(), "bookingnya baru besok")
	startsIn(t, mineID, 45)
	call(t, http.StatusOK, http.MethodPost, scan, customer.Token, nil)
	assert.Equal(t, "CHECKED_IN", findBooking(t, customer, mineID).Status)

	// Portal staf.
	portal := strings.TrimPrefix(set.StaffURL, "http://app.test")
	call(t, http.StatusNotFound, http.MethodPost, "/staff/checkin/"+set.Code+"/verify", "", map[string]string{"pin": "482913"})
	login := func(want int, pin string) envelope {
		t.Helper()
		return call(t, want, http.MethodPost, portal+"/verify", "", map[string]string{"pin": pin})
	}
	pin := func(body map[string]any) { t.Helper(); call(t, http.StatusOK, http.MethodPost, base+"/staff-pin", owner.Token, body) }
	assert.Equal(t, "STAFF_PORTAL_OFF", login(http.StatusForbidden, "482913").code())
	pin(map[string]any{"pin": "482913"})
	assert.Equal(t, "STAFF_PIN_WRONG", login(http.StatusUnauthorized, "482914").code())
	token := decode[struct{ Token string }](t, login(http.StatusOK, "482913")).Token

	// Sekitar tengah malam WIB, +1 menit bisa jatuh di hari berikutnya; -30 selalu tumpang tindih dengan hari ini.
	bookingSQL(t, `DELETE FROM bookings WHERE id = $1`, mineID)
	startsIn(t, otherID, -30)
	startsIn(t, elsewhere, -30)
	day := get[staffDay](t, portal+"/bookings", token)
	require.Len(t, day.Bookings, 1)
	assert.Equal(t, "RENTER U.", day.Bookings[0].Customer, "bukan nama asli")
	assert.Equal(t, "Ruang Uji", day.Bookings[0].Room)
	raw := string(call(t, http.StatusOK, http.MethodGet, portal+"/bookings", token, nil).Data)
	for _, word := range []string{"price", "amount", "commission", "currency", "phone", "email"} {
		assert.False(t, strings.Contains(raw, word), word)
	}
	call(t, http.StatusNotFound, http.MethodPost, portal+"/bookings/"+elsewhere, token, nil)
	call(t, http.StatusOK, http.MethodPost, portal+"/bookings/"+otherID, token, nil)
	assert.Equal(t, "CHECKED_IN", findBooking(t, stranger, otherID).Status)
	call(t, http.StatusUnauthorized, http.MethodGet, "/bookings/me", token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, portal+"/bookings", owner.Token, nil)

	pin(map[string]any{"pin": "730164"})
	call(t, http.StatusUnauthorized, http.MethodGet, portal+"/bookings", token, nil)
	login(http.StatusUnauthorized, "482913")
	login(http.StatusOK, "730164")
	pin(map[string]any{"disable": true})
	login(http.StatusForbidden, "730164")
}

// Tebakan yang dikirim bersamaan, langsung ke booking-service supaya batas per IP di gateway tidak ikut menahan.
func TestTebakanPINBersamaan(t *testing.T) {
	owner := register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	base := "/owner/spaces/" + s.ID
	call(t, http.StatusOK, http.MethodPost, base+"/staff-pin", owner.Token, map[string]any{"pin": "482913"})
	verify := bookingURL + "/api/v1" + strings.TrimPrefix(get[checkinSettings](t, base+"/checkin-settings", owner.Token).StaffURL, "http://app.test") + "/verify"
	var wrong, locked atomic.Int32
	var wg sync.WaitGroup
	for range 25 {
		wg.Go(func() {
			status, _, err := send(http.MethodPost, verify, "", map[string]string{"pin": "000001"})
			assert.NoError(t, err)
			switch status {
			case http.StatusUnauthorized:
				wrong.Add(1)
			case http.StatusTooManyRequests:
				locked.Add(1)
			}
		})
	}
	wg.Wait()
	assert.EqualValues(t, 10, wrong.Load())
	assert.EqualValues(t, 15, locked.Load())
	status, _, err := send(http.MethodPost, verify, "", map[string]string{"pin": "482913"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, status)
	// PIN baru dari pemiliknya membuka lagi portalnya.
	call(t, http.StatusOK, http.MethodPost, base+"/staff-pin", owner.Token, map[string]any{"pin": "730164"})
	status, _, err = send(http.MethodPost, verify, "", map[string]string{"pin": "730164"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
}
