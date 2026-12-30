package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
)

// paymentWarning adalah sisa waktu bayar saat customer diperingatkan.
const paymentWarning = 5 * time.Minute

// sendReminders mengirim notifikasi dan email untuk jadwal yang sudah dekat dan batas bayar yang hampir habis.
func (s *Bookings) sendReminders(ctx context.Context) {
	due, err := s.repo.ClaimReminders(ctx, time.Now(), paymentWarning)
	if err != nil {
		slog.Error("pengingat booking tidak bisa diproses", "err", err)
		return
	}
	for _, r := range due {
		s.publish(events.BookingReminder, r)
		subject, body := reminderMail(r, s.cfg.PublicAppURL)
		s.publish(events.NotificationSend, events.Notification{UserID: r.UserID, Subject: subject, Body: body})
	}
}

func reminderMail(r models.Reminder, appURL string) (subject, body string) {
	zone, err := time.LoadLocation(r.Timezone)
	if err != nil {
		zone = time.UTC
	}
	start := r.StartTime.In(zone).Format("02-01-2006 15:04 MST")
	link := appURL + "/my-bookings"
	switch r.Kind {
	case models.ReminderPayment:
		return "Selesaikan pembayaran booking kamu",
			fmt.Sprintf("Booking %s (%s) belum dibayar. Slot lepas pukul %s.\n\nBayar di %s", r.SpaceTitle, start, r.PayBefore.In(zone).Format("15:04 MST"), link)
	case models.ReminderHour:
		return "Jadwalmu mulai dalam 1 jam",
			fmt.Sprintf("%s mulai %s. Siapkan QR check-in di %s", r.SpaceTitle, start, link)
	default:
		return "Jadwalmu besok",
			fmt.Sprintf("%s mulai %s.\n\nLihat detailnya di %s", r.SpaceTitle, start, link)
	}
}
