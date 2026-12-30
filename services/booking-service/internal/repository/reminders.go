package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// ClaimReminders mencatat lalu mengembalikan pengingat yang sudah waktunya. Mencatat dan memilih dalam satu perintah,
// jadi dua instance tidak mengirim pengingat yang sama.
//
// "day" 24 jam sebelum mulai dan "hour" 1 jam sebelum mulai, hanya untuk booking yang dibuat lebih awal dari itu.
// "payment" dikirim saat sisa waktu bayar tinggal warn.
func (r *Bookings) ClaimReminders(ctx context.Context, now time.Time, warn time.Duration) ([]models.Reminder, error) {
	rows, err := r.pool.Query(ctx, `
		WITH due AS (
			SELECT id, 'day' AS kind, start_time FROM bookings
			 WHERE status = 'CONFIRMED' AND start_time > $1::timestamptz + interval '1 hour'
			   AND start_time <= $1::timestamptz + interval '24 hours' AND created_at < start_time - interval '24 hours'
			UNION ALL
			SELECT id, 'hour', start_time FROM bookings
			 WHERE status = 'CONFIRMED' AND start_time > $1::timestamptz
			   AND start_time <= $1::timestamptz + interval '1 hour' AND created_at < start_time - interval '1 hour'
			UNION ALL
			SELECT id, 'payment', start_time FROM bookings
			 WHERE status = 'PENDING_PAYMENT' AND created_at > $2 AND created_at <= $3
		), claimed AS (
			INSERT INTO booking_reminders (booking_id, kind, start_time) SELECT id, kind, start_time FROM due
			ON CONFLICT DO NOTHING RETURNING booking_id, kind
		)
		SELECT b.id, c.kind, b.renter_id, b.space_title, b.start_time, b.timezone, b.created_at
		  FROM claimed c JOIN bookings b ON b.id = c.booking_id`,
		now, now.Add(-r.hold), now.Add(-r.hold+warn))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (m models.Reminder, err error) {
		var created time.Time
		err = row.Scan(&m.BookingID, &m.Kind, &m.UserID, &m.SpaceTitle, &m.StartTime, &m.Timezone, &created)
		m.PayBefore = created.Add(r.hold)
		return m, err
	})
}
