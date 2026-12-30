package models

import "time"

const (
	ReminderDay     = "day"
	ReminderHour    = "hour"
	ReminderPayment = "payment"
)

// Reminder adalah isi event booking.reminder. PayBefore hanya dipakai pengingat pembayaran.
type Reminder struct {
	BookingID  string    `json:"booking_id"`
	Kind       string    `json:"kind"`
	UserID     string    `json:"user_id"`
	SpaceTitle string    `json:"space_title"`
	StartTime  time.Time `json:"start_time"`
	Timezone   string    `json:"timezone"`
	PayBefore  time.Time `json:"pay_before"`
}
