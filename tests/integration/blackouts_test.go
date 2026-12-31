//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlokirJadwal(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	const local = "2006-01-02T15:04"
	block := func(from, to int) map[string]string {
		return map[string]string{"space_id": s.ID, "from": at(from).Format(local), "to": at(to).Format(local), "reason": "servis AC"}
	}

	call(t, http.StatusNotFound, http.MethodPost, "/owner/blackouts", register(t, "PROVIDER").Token, block(10, 12))
	id := decode[struct {
		ID string `json:"id"`
	}](t, call(t, http.StatusCreated, http.MethodPost, "/owner/blackouts", owner.Token, block(10, 12))).ID

	status, code, _, _, err := book(customer.Token, "", bookingBody(s, 11, 13))
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, status)
	assert.Equal(t, "SLOT_TAKEN", code)

	// Booking yang sudah ada tidak bisa ditimpa.
	confirmedBooking(t, customer, s, 14, 16)
	call(t, http.StatusConflict, http.MethodPost, "/owner/blackouts", owner.Token, block(15, 17))

	call(t, http.StatusNotFound, http.MethodDelete, "/owner/blackouts/"+id, register(t, "PROVIDER").Token, nil)
	call(t, http.StatusOK, http.MethodDelete, "/owner/blackouts/"+id, owner.Token, nil)
	confirmedBooking(t, customer, s, 10, 12)
}

func TestStatusRuangan(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	b := confirmedBooking(t, customer, s, 14, 16)
	day := at(10).Format(time.DateOnly)
	close := map[string]any{"status": "MAINTENANCE", "status_note": "servis AC", "closed_from": day, "closed_until": day}
	call(t, http.StatusOK, http.MethodPatch, "/rooms/"+s.ID, owner.Token, close) // room bawaan ber-ID sama dengan space-nya

	status, _, _, message, err := book(customer.Token, "", bookingBody(s, 11, 13))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, status, message)

	// Booking yang sudah dibayar tidak dibatalkan, tetapi ditampilkan ke owner.
	listed := decode[[]struct {
		ID string `json:"id"`
	}](t, call(t, http.StatusOK, http.MethodGet, "/owner/closure-bookings?space_id="+s.ID+"&room_id="+s.ID+"&from="+day+"&until="+day, owner.Token, nil))
	require.Len(t, listed, 1)
	assert.Equal(t, b, listed[0].ID)

	call(t, http.StatusOK, http.MethodPatch, "/rooms/"+s.ID, owner.Token, map[string]any{"status": "AVAILABLE"})
	confirmedBooking(t, customer, s, 10, 12)
}

func TestCatatanAkses(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 14, 16)
	note := func() string {
		return decode[struct {
			Note string `json:"access_note"`
		}](t, call(t, http.StatusOK, http.MethodGet, "/bookings/"+id, customer.Token, nil)).Note
	}
	call(t, http.StatusOK, http.MethodPut, "/owner/access-notes", owner.Token, map[string]string{"space_id": s.ID, "room_id": s.ID, "note": "Kode pintu 1234"})
	assert.Equal(t, "Kode pintu 1234", note())
	call(t, http.StatusOK, http.MethodPut, "/owner/bookings/"+id+"/access-note", owner.Token, map[string]string{"note": "Kode pintu 9999"})
	assert.Equal(t, "Kode pintu 9999", note(), "catatan per booking menang")

	other := register(t, "PROVIDER")
	call(t, http.StatusNotFound, http.MethodPut, "/owner/bookings/"+id+"/access-note", other.Token, map[string]string{"note": "x"})
	call(t, http.StatusNotFound, http.MethodGet, "/owner/bookings/"+id+"/access-note", other.Token, nil)
	call(t, http.StatusNotFound, http.MethodGet, "/owner/access-notes?space_id="+s.ID, other.Token, nil)

	// Belum dibayar: tidak terlihat.
	unpaid := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 12)))
	id = unpaid.Booking.ID
	assert.Empty(t, note())
}

func TestDataPerusahaan(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 14, 16)
	body := map[string]string{"company_name": "PT Contoh", "tax_id": "01.234.567.8-901.000", "address": "Jl. Contoh 1"}
	call(t, http.StatusOK, http.MethodPut, "/bookings/"+id+"/billing", customer.Token, body)
	got := decode[struct {
		Billing struct {
			Name string `json:"company_name"`
		} `json:"billing"`
		CanBill bool `json:"can_bill"`
	}](t, call(t, http.StatusOK, http.MethodGet, "/bookings/"+id, customer.Token, nil))
	assert.Equal(t, "PT Contoh", got.Billing.Name)
	assert.True(t, got.CanBill)
	call(t, http.StatusNotFound, http.MethodPut, "/bookings/"+id+"/billing", register(t, "RENTER").Token, body)
	call(t, http.StatusUnprocessableEntity, http.MethodPut, "/bookings/"+id+"/billing", customer.Token, map[string]string{"tax_id": "123456789"})

	unpaid := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 12)))
	call(t, http.StatusUnprocessableEntity, http.MethodPut, "/bookings/"+unpaid.Booking.ID+"/billing", customer.Token, body)
}
