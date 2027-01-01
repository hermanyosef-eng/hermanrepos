package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
)

const feedToken = "token-feed-yang-benar"

type silentBus struct{}

func (silentBus) Publish(context.Context, string, any) error { return nil }

// store sekaligus menjadi PaymentProvider: yang dipakai di sini hanya refund ke saldo.
func (s *store) CreateCharge(context.Context, payment.Charge) (payment.Checkout, error) {
	return payment.Checkout{}, nil
}
func (s *store) ParseWebhook(http.Header, []byte) (payment.Event, error) { return payment.Event{}, nil }
func (s *store) ChargesMoney() bool                                    { return false }
func (s *store) Refund(_ context.Context, r models.Refund) (bool, error) {
	s.refunds = append(s.refunds, r)
	return true, nil
}
func (s *store) MarkRefundCredited(context.Context, string) (bool, error) { return true, nil }

// Reschedule meniru constraint bookings_room_no_overlap.
func (s *store) Charges(context.Context, string) ([]models.Charge, error) { return nil, nil }

func (s *store) Reschedule(_ context.Context, b models.Booking, start, end time.Time, _ time.Duration) (models.Booking, error) {
	for _, x := range s.bookings {
		if x.ID != b.ID && x.RoomID == b.RoomID && x.StartTime.Before(end) && start.Before(x.EndTime) {
			return b, repository.ErrOverlap
		}
	}
	b.StartTime, b.EndTime, b.RescheduleCount = start, end, b.RescheduleCount+1
	s.bookings[b.ID] = b
	return b, nil
}

// CancelByRenter mencatat uangnya seperti closeBooking di repository.
func (s *store) CancelByRenter(_ context.Context, b models.Booking, x models.Settlement, _ string) (string, error) {
	b.Status, b.CancelPenaltyAmount, b.OwnerNetAmount, b.CommissionAmount, b.RefundAmount = models.StatusCancelled, x.PenaltyAmount, x.PenaltyAmount, 0, x.RefundAmount
	s.bookings[b.ID] = b
	return "c1", nil
}

func (s *store) ActiveInRoom(_ context.Context, room string, _ time.Time) (out []models.Booking, _ error) {
	for _, b := range s.bookings {
		if b.RoomID == room && b.Status == models.StatusConfirmed {
			out = append(out, b)
		}
	}
	return out, nil
}

func spaceRules() models.SpaceRules {
	hours := make([]models.OperatingHours, 7)
	for i := range hours {
		hours[i] = models.OperatingHours{DayOfWeek: i, OpenTime: "00:00", CloseTime: "24:00"}
	}
	return models.SpaceRules{ID: spaceID, OwnerID: "owner", Title: "Ruang", Currency: "IDR", Timezone: "Asia/Jakarta", OperatingHours: hours, IsAvailable: true,
		Rooms: []models.Room{{ID: spaceID, Name: "Ruang", PricePerHour: 100_000, MinDurationHours: 1, DurationStepHours: 1}}}
}

// inDays mengembalikan pukul 10.00 WIB, sekian hari dari sekarang.
func inDays(t *testing.T, days, hour int) time.Time {
	t.Helper()
	wib, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	d := time.Now().In(wib).AddDate(0, 0, days)
	return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, wib)
}

// confirmed: sewa 2 jam Rp200.000, biaya admin Rp5.000, PPN Rp22.000, bebas denda sampai H-3, denda 50%.
func confirmed(id string, start time.Time) models.Booking {
	invoice := "INV-ID-202612-0009"
	b := models.Booking{ID: id, SpaceID: spaceID, RoomID: spaceID, SpaceTitle: "Ruang", RenterID: "customer", OwnerID: "owner", StartTime: start, EndTime: start.Add(2 * time.Hour),
		DurationHours: 2, Currency: "IDR", Timezone: "Asia/Jakarta", Status: models.StatusConfirmed, InvoiceNumber: &invoice,
		Policy: models.Policy{RescheduleDeadlineDays: 1, CancelFreeDaysBefore: 3, LateCancelPenaltyPercent: 5000},
		Price:  models.Calculate(200_000, 0, models.Fees{Admin: 5000, Tax: 1100}, 2500, nil)}
	b.TotalPrice = b.TotalPaidAmount
	return b
}

func code(t *testing.T, body []byte) string {
	t.Helper()
	var e struct {
		Error *struct{ Code string }
	}
	require.NoError(t, json.Unmarshal(body, &e))
	if e.Error == nil {
		return ""
	}
	return e.Error.Code
}

func TestBookingHariIniDitolak(t *testing.T) {
	c, _ := newClient(t)
	for _, days := range []int{0, -1} {
		start := inDays(t, days, 23)
		body := fmt.Sprintf(`{"space_id":%q,"start_time":%q,"end_time":%q}`, spaceID, start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339))
		for _, path := range []string{"/bookings", "/bookings/calculate"} {
			w := c.do("customer:customer", "POST", path, body)
			assert.Equal(t, 400, w.Code, w.Body.String())
			assert.Equal(t, "BOOKING_TOO_SOON", code(t, w.Body.Bytes()))
		}
	}
}

func TestReschedule(t *testing.T) {
	for _, tc := range []struct {
		name    string
		days    int // jadwal lama, hari dari sekarang
		who     string
		to      time.Time
		want    int
		code    string
	}{
		{"H-1 ke lusa", 1, "customer:customer", inDays(t, 2, 14), 200, ""},
		{"kurang dari H-1", 0, "customer:customer", inDays(t, 2, 14), 400, "RESCHEDULE_TOO_LATE"},
		{"jadwal baru hari ini", 1, "customer:customer", inDays(t, 0, 23), 400, "BOOKING_TOO_SOON"},
		{"slot sudah terisi", 1, "customer:customer", inDays(t, 5, 11), 409, "SLOT_TAKEN"},
		{"bergeser satu jam dari jadwalnya sendiri", 1, "customer:customer", inDays(t, 1, 22), 200, ""},
		{"jadwal yang sama", 1, "customer:customer", inDays(t, 1, 23), 422, "BOOKING_RULE"},
		{"tidak di awal jam", 1, "customer:customer", inDays(t, 3, 9).Add(30 * time.Minute), 422, "BOOKING_RULE"},
		{"milik orang lain", 1, "customer:lain", inDays(t, 2, 14), 404, "NOT_FOUND"},
		{"pemilik space", 1, "spaceowner:owner", inDays(t, 2, 14), 403, "FORBIDDEN"},
		{"tanpa login", 1, "", inDays(t, 2, 14), 401, "UNAUTHORIZED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, s := newClient(t)
			old := confirmed(otherID, inDays(t, tc.days, 23))
			if tc.days == 0 {
				// Harus belum mulai pada jam berapa pun test ini jalan.
				old = confirmed(otherID, time.Now().Add(time.Minute))
			}
			s.bookings = map[string]models.Booking{otherID: old, paidID: confirmed(paidID, inDays(t, 5, 10))}
			w := c.do(tc.who, "POST", "/bookings/"+otherID+"/reschedule", fmt.Sprintf(`{"start_time":%q}`, tc.to.Format(time.RFC3339)))
			require.Equal(t, tc.want, w.Code, w.Body.String())
			got := s.bookings[otherID]
			if tc.want == 200 {
				assert.True(t, got.StartTime.Equal(tc.to))
				assert.Equal(t, 2*time.Hour, got.EndTime.Sub(got.StartTime), "durasinya tetap")
				assert.Equal(t, old.TotalPrice, got.TotalPrice, "harganya tetap")
				assert.Equal(t, 1, got.RescheduleCount)
				return
			}
			assert.Equal(t, tc.code, code(t, w.Body.Bytes()))
			assert.True(t, got.StartTime.Equal(old.StartTime), "jadwal lama tidak berubah")
		})
	}
	t.Run("belum dibayar", func(t *testing.T) {
		c, s := newClient(t)
		b := confirmed(otherID, inDays(t, 4, 10))
		b.Status = models.StatusPending
		s.bookings = map[string]models.Booking{otherID: b}
		assert.Equal(t, 409, c.do("customer:customer", "POST", "/bookings/"+otherID+"/reschedule", `{"start_time":"2030-01-01T03:00:00Z"}`).Code)
		assert.Equal(t, 400, c.do("customer:customer", "POST", "/bookings/"+otherID+"/reschedule", `{}`).Code)
	})
}

func TestBatalSesuaiKebijakan(t *testing.T) {
	for _, tc := range []struct {
		name            string
		days            int
		penalty, refund int64
	}{
		{"H-3 bebas denda", 3, 0, 222_000},
		{"H-2 kena denda 50%", 2, 100_000, 122_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, s := newClient(t)
			s.bookings = map[string]models.Booking{otherID: confirmed(otherID, inDays(t, tc.days, 10))}
			path := "/bookings/" + otherID + "/cancel"
			assert.Equal(t, 404, c.do("customer:lain", "POST", path, "{}").Code)
			assert.Equal(t, 403, c.do("spaceowner:owner", "POST", path, "{}").Code)
			w := c.do("customer:customer", "POST", path, `{"refund_amount":227000}`)
			assert.Equal(t, "BOOKING_CHANGED", code(t, w.Body.Bytes()), "refund yang disetujui customer harus sama")
			assert.Empty(t, s.refunds)

			w = c.do("customer:customer", "POST", path, fmt.Sprintf(`{"refund_amount":%d}`, tc.refund))
			require.Equal(t, 200, w.Code, w.Body.String())
			b := s.bookings[otherID]
			assert.Equal(t, models.StatusCancelled, b.Status)
			assert.Equal(t, tc.penalty, b.CancelPenaltyAmount)
			assert.Equal(t, tc.penalty, b.OwnerNetAmount, "denda 100% untuk pemilik space")
			assert.Zero(t, b.CommissionAmount, "platform tidak memotong denda")
			assert.Equal(t, tc.refund, b.RefundAmount)
			require.Len(t, s.refunds, 1)
			assert.Equal(t, tc.refund, s.refunds[0].Amount, "biaya admin tidak ikut kembali")
			assert.Equal(t, "customer", s.refunds[0].UserID)
			assert.Equal(t, 409, c.do("customer:customer", "POST", path, "{}").Code, "tidak bisa dibatalkan dua kali")
			assert.Len(t, s.refunds, 1)
		})
	}
	t.Run("denda 100% hanya mengembalikan pajak", func(t *testing.T) {
		c, s := newClient(t)
		b := confirmed(otherID, inDays(t, 1, 10))
		b.LateCancelPenaltyPercent = 10000
		s.bookings = map[string]models.Booking{otherID: b}
		require.Equal(t, 200, c.do("customer:customer", "POST", "/bookings/"+otherID+"/cancel", "{}").Code)
		require.Len(t, s.refunds, 1)
		assert.EqualValues(t, 22_000, s.refunds[0].Amount)
		assert.EqualValues(t, 200_000, s.bookings[otherID].OwnerNetAmount)
	})
}

// Celah lama: pindahkan booking H+2 ke H+30, lalu batalkan tanpa denda.
func TestRescheduleLaluBatalTetapKenaDenda(t *testing.T) {
	c, s := newClient(t)
	b := confirmed(otherID, inDays(t, 2, 10))
	b.OriginalStartAt = b.StartTime
	s.bookings = map[string]models.Booking{otherID: b}
	path := "/bookings/" + otherID
	move := func(days int) *httptest.ResponseRecorder {
		return c.do("customer:customer", "POST", path+"/reschedule", fmt.Sprintf(`{"start_time":%q}`, inDays(t, days, 10).Format(time.RFC3339)))
	}
	require.Equal(t, 200, move(30).Code)
	assert.True(t, s.bookings[otherID].OriginalStartAt.Equal(inDays(t, 2, 10)), "jadwal awal tidak berubah")

	w := move(40)
	assert.Equal(t, 400, w.Code)
	assert.Equal(t, "RESCHEDULE_LIMIT", code(t, w.Body.Bytes()))
	assert.Contains(t, w.Body.String(), "Booking hanya dapat di-reschedule maksimal 1 kali.")

	require.Equal(t, 200, c.do("customer:customer", "POST", path+"/cancel", "{}").Code)
	assert.EqualValues(t, 100_000, s.bookings[otherID].CancelPenaltyAmount, "denda 50%")
	assert.EqualValues(t, 122_000, s.bookings[otherID].RefundAmount)
}

func TestKalender(t *testing.T) {
	c, s := newClient(t)
	cancelled := confirmed(holdID, inDays(t, 4, 10))
	cancelled.Status = models.StatusCancelled
	s.bookings = map[string]models.Booking{otherID: confirmed(otherID, inDays(t, 3, 10)), holdID: cancelled}
	for who, want := range map[string]int{"customer:customer": 200, "spaceowner:owner": 200, "customer:owner": 200, "superadmin:a": 200, "co_admin:b": 200,
		"customer:lain": 404, "spaceowner:lain": 404, "": 401} {
		w := c.do(who, "GET", "/bookings/"+otherID+"/calendar.ics", "")
		assert.Equal(t, want, w.Code, who)
		if want == 200 {
			assert.Equal(t, icsType, w.Header().Get("Content-Type"))
			assert.Contains(t, w.Body.String(), "UID:"+otherID+"@lockinspace")
		}
	}
	assert.Equal(t, 409, c.do("customer:customer", "GET", "/bookings/"+holdID+"/calendar.ics", "").Code)

	feed := "/rooms/" + spaceID + "/calendar.ics"
	for _, q := range []string{"", "?token=", "?token=salah", "?token=" + feedToken + "x", "?token=" + strings.Repeat("a", 500)} {
		w := c.do("", "GET", feed+q, "")
		assert.Equal(t, 404, w.Code, q)
		assert.NotContains(t, w.Body.String(), "VCALENDAR")
	}
	w := c.do("", "GET", feed+"?token="+feedToken, "")
	require.Equal(t, 200, w.Code)
	body := w.Body.String()
	assert.True(t, strings.HasPrefix(body, "BEGIN:VCALENDAR\r\n") && strings.HasSuffix(body, "END:VCALENDAR\r\n"))
	assert.Equal(t, 1, strings.Count(body, "BEGIN:VEVENT"), "booking yang batal tidak ikut")
	assert.NotContains(t, body, "Sari", "nama customer tidak ada di feed")
}

func (s *store) AccessNotes(context.Context, []string) (map[string]string, error) { return nil, nil }

func (s *store) Billings(context.Context, []string) (map[string]models.Billing, error) { return nil, nil }
