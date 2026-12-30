//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPengingatBooking(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 10, 12)
	// Booking seolah dibuat tiga hari lalu untuk 20 jam lagi.
	bookingSQL(t, `UPDATE bookings SET created_at = now() - interval '3 days', start_time = now() + interval '20 hours',
		end_time = now() + interval '22 hours' WHERE id = $1`, id)

	count := func() (n int) {
		for _, note := range get[notificationList](t, "/notifications", customer.Token).Notifications {
			if note.Title == "Jadwalmu besok" {
				n++
			}
		}
		return n
	}
	assert.Eventually(t, func() bool { return count() == 1 }, 90*time.Second, 3*time.Second)
}
