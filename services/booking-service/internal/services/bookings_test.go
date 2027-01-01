package services

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/payment"
)

func priced(b models.Booking, in models.PriceInput) models.Booking {
	b.Price = models.Calculate(in.Subtotal, 0, in.Fees, models.MaxCommission, nil)
	b.OwnerID, b.TotalPrice = in.OwnerID, b.TotalPaidAmount
	return b
}

// storeMock hanya mengisi method yang dipakai test. Method lain memanggil Store yang nil, jadi langsung panic.
type storeMock struct {
	mock.Mock
	Store
}

// Create menghitung harga seperti repository, tanpa voucher dan dengan komisi tertinggi.
func (m *storeMock) Create(_ context.Context, b models.Booking, in models.PriceInput, buffer time.Duration) (models.Booking, error) {
	b = priced(b, in)
	a := m.Called(b, buffer)
	b.ID = "b1"
	return b, a.Error(0)
}
func (m *storeMock) SetPayment(_ context.Context, id, ref, url string) error {
	return m.Called(id, ref, url).Error(0)
}
func (m *storeMock) PaymentURL(_ context.Context, id string) (string, error) {
	a := m.Called(id)
	return a.String(0), a.Error(1)
}
func (m *storeMock) Cancel(_ context.Context, id string) error { return m.Called(id).Error(0) }
func (m *storeMock) ByID(_ context.Context, id string) (models.Booking, error) {
	a := m.Called(id)
	return a.Get(0).(models.Booking), a.Error(1)
}
func (m *storeMock) ApplyPayment(_ context.Context, id, ref string, amount int64, currency, status string) (models.Booking, bool, error) {
	a := m.Called(id, ref, amount, status)
	return a.Get(0).(models.Booking), a.Bool(1), a.Error(2)
}
func (m *storeMock) Cancellation(_ context.Context, id string) (models.CancellationDetail, error) {
	a := m.Called(id)
	return a.Get(0).(models.CancellationDetail), a.Error(1)
}
func (m *storeMock) RequestCancellation(_ context.Context, in models.Cancellation) (models.Cancellation, error) {
	err := m.Called(in).Error(0)
	in.ID = "c1"
	return in, err
}
func (m *storeMock) Resolve(_ context.Context, d models.CancellationDetail, responder, actor string, approve bool, note string) (models.Cancellation, error) {
	return d.Cancellation, m.Called(responder, actor, approve, note).Error(0)
}
func (m *storeMock) EscalateFor(_ context.Context, id string) ([]models.CancellationDetail, error) {
	a := m.Called(id)
	return a.Get(0).([]models.CancellationDetail), a.Error(1)
}

func (m *storeMock) UncreditedRefunds(context.Context) ([]models.Refund, error) {
	a := m.Called()
	return a.Get(0).([]models.Refund), a.Error(1)
}
func (m *storeMock) MarkRefundCredited(_ context.Context, id string) (bool, error) {
	a := m.Called(id)
	return a.Bool(0), a.Error(1)
}

type published struct {
	event string
	data  any
}

// bus menampung event di channel karena service mengirimnya di goroutine terpisah.
type bus chan published

func (b bus) Publish(_ context.Context, event string, data any) error {
	b <- published{event, data}
	return nil
}

func (b bus) next(t *testing.T) published {
	t.Helper()
	select {
	case e := <-b:
		return e
	case <-time.After(3 * time.Second):
		t.Fatal("event tidak dikirim")
		return published{}
	}
}

func (b bus) none(t *testing.T) {
	t.Helper()
	select {
	case e := <-b:
		t.Fatalf("event %s seharusnya tidak dikirim", e.event)
	case <-time.After(50 * time.Millisecond):
	}
}

// world adalah jawaban tiruan dari auth-service, space-service, dan payment gateway.
type world struct {
	inactive      map[string]bool // ID user nonaktif
	spaceDown     bool
	buffer        int
	rooms         []models.Room // kosong berarti satu room default
	paymentBroken bool
	brandPhone, brandEmail, locationPhone string
	refund        func(body []byte, signature string) int // status jawaban auth-service untuk /internal/refunds
}

func newService(t *testing.T, w world) (*Bookings, *storeMock, bus) {
	t.Helper()
	reply := func(rw http.ResponseWriter, data any) { _ = json.NewEncoder(rw).Encode(map[string]any{"data": data}) }
	mux := http.NewServeMux()
	mux.HandleFunc("GET /internal/users", func(rw http.ResponseWriter, r *http.Request) {
		var out []models.UserInfo
		for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
			u := models.UserInfo{ID: id, Name: id, IsActive: !w.inactive[id]}
			if id == "owner" {
				u.ContactPhone, u.ContactEmail = w.brandPhone, w.brandEmail
			}
			out = append(out, u)
		}
		reply(rw, out)
	})
	mux.HandleFunc("POST /internal/refunds", func(rw http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		status := http.StatusOK
		if w.refund != nil {
			status = w.refund(body, r.Header.Get(payment.InternalSignatureHeader))
		}
		rw.WriteHeader(status)
		reply(rw, map[string]bool{"credited": true})
	})
	mux.HandleFunc("GET /internal/spaces/{id}", func(rw http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "s1" {
			rw.WriteHeader(http.StatusNotFound)
			return
		}
		hours := make([]models.OperatingHours, 7)
		for i := range hours {
			hours[i] = models.OperatingHours{DayOfWeek: i, OpenTime: "09:00", CloseTime: "21:00"}
		}
		rooms := w.rooms
		if rooms == nil {
			rooms = []models.Room{{ID: "s1", Name: "Ruang", PricePerHour: 100_000, MinDurationHours: 1, DurationStepHours: 1, BufferMinutes: w.buffer}}
		}
		reply(rw, models.SpaceRules{ID: "s1", OwnerID: "owner", Title: "Ruang", PricePerHour: 100_000, MinDurationHours: 1, DurationStepHours: 1,
			BufferMinutes: w.buffer, Currency: "IDR", Timezone: "Asia/Jakarta", OperatingHours: hours, IsAvailable: !w.spaceDown, Rooms: rooms,
			Policy: models.Policy{RescheduleDeadlineDays: 1, CancelFreeDaysBefore: 3, LateCancelPenaltyPercent: 5000}})
	})
	mux.HandleFunc("GET /internal/space-summaries", func(rw http.ResponseWriter, _ *http.Request) {
		reply(rw, []models.SpaceSummary{{ID: "s1", OwnerID: "owner", Title: "Ruang", ContactPhone: w.locationPhone}})
	})
	mux.HandleFunc("POST /api/v1/charges", func(rw http.ResponseWriter, r *http.Request) {
		if w.paymentBroken {
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		reply(rw, map[string]string{"payment_ref": "PAY-1", "checkout_path": "/checkout/PAY-1"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	store, events := &storeMock{}, make(bus, 10)
	t.Cleanup(func() { store.AssertExpectations(t) })
	cfg := config.Config{SpaceServiceURL: srv.URL, AuthServiceURL: srv.URL, PaymentURL: srv.URL,
		PublicPaymentURL: "http://pay", PublicAppURL: "http://app", WebhookSecret: "x", JWTSecret: "rahasia-internal"}
	return NewBookings(cfg, store, events, payment.New(cfg)), store, events
}

// session mengembalikan jadwal besok lusa pukul 10.00 WIB.
func session(t *testing.T, hours int) (time.Time, time.Time) {
	t.Helper()
	wib, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	d := time.Now().In(wib).AddDate(0, 0, 2)
	start := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, wib)
	return start, start.Add(time.Duration(hours) * time.Hour)
}

func TestCreate(t *testing.T) {
	start, end := session(t, 3)

	t.Run("harga dihitung backend dan buffer diteruskan", func(t *testing.T) {
		s, store, b := newService(t, world{buffer: 30})
		store.On("Create", mock.MatchedBy(func(b models.Booking) bool {
			return b.RoomID == "s1" && b.SpaceTitle == "Ruang" && b.TotalPrice == 300_000+5_000+33_000 && b.SubtotalAmount == 300_000 && b.OwnerNetAmount == 225_000 && b.OwnerID == "owner" && b.DurationHours == 3 && b.RenterID == "cust"
		}), 30*time.Minute).Return(nil)
		store.On("SetPayment", "b1", "PAY-1", "http://pay/checkout/PAY-1").Return(nil)
		out, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "", Start: start, End: end})
		require.NoError(t, err)
		assert.Equal(t, "http://pay/checkout/PAY-1", out.PaymentURL)
		assert.Equal(t, events.BookingCreated, b.next(t).event)
	})
	for _, tc := range []struct {
		name  string
		world world
		space string
		want  error
	}{
		{"penyewa nonaktif", world{inactive: map[string]bool{"cust": true}}, "s1", ErrRenterInactive},
		{"pemilik space nonaktif", world{spaceDown: true}, "s1", ErrSpaceInactive},
		{"space tidak ada", world{}, "lain", ErrSpaceNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, b := newService(t, tc.world)
			_, err := s.Create(t.Context(), "cust", Order{SpaceID: tc.space, RoomID: "", Start: start, End: end})
			assert.ErrorIs(t, err, tc.want)
			store.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
			b.none(t)
		})
	}
	t.Run("space milik sendiri", func(t *testing.T) {
		s, store, b := newService(t, world{})
		_, err := s.Create(t.Context(), "owner", Order{SpaceID: "s1", RoomID: "", Start: start, End: end})
		assert.ErrorIs(t, err, ErrOwnSpace)
		store.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		b.none(t)
	})
	t.Run("hari ini dan yang sudah lewat", func(t *testing.T) {
		s, store, b := newService(t, world{})
		for _, days := range []int{-2, -3} {
			_, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", Start: start.AddDate(0, 0, days), End: end.AddDate(0, 0, days)})
			assert.ErrorIs(t, err, models.ErrTooSoon)
		}
		store.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		b.none(t)
	})
	t.Run("kebijakan space disalin ke booking", func(t *testing.T) {
		s, store, _ := newService(t, world{})
		store.On("Create", mock.MatchedBy(func(b models.Booking) bool { return b.Policy == models.Policy{RescheduleDeadlineDays: 1, CancelFreeDaysBefore: 3, LateCancelPenaltyPercent: 5000} }), mock.Anything).Return(nil)
		store.On("SetPayment", "b1", "PAY-1", "http://pay/checkout/PAY-1").Return(nil)
		_, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", Start: start, End: end})
		require.NoError(t, err)
	})
	t.Run("di luar jam buka", func(t *testing.T) {
		s, _, _ := newService(t, world{})
		_, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "", Start: start.Add(9*time.Hour), End: end.Add(9*time.Hour)})
		assert.ErrorAs(t, err, &RuleError{})
	})
	t.Run("slot sudah diambil", func(t *testing.T) {
		s, store, b := newService(t, world{})
		store.On("Create", mock.Anything, time.Duration(0)).Return(repository.ErrOverlap)
		_, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "", Start: start, End: end})
		assert.ErrorIs(t, err, repository.ErrOverlap)
		b.none(t)
	})
	t.Run("permintaan yang dikirim ulang", func(t *testing.T) {
		old := models.Booking{ID: "b1", RoomID: "s1", RenterID: "cust", StartTime: start, EndTime: end, Status: models.StatusPending, CreatedAt: time.Now()}
		o := Order{SpaceID: "s1", Start: start, End: end, Key: "kunci"}
		for name, tc := range map[string]struct {
			change func(*models.Booking)
			url    string
			want   error
		}{
			"dijawab dengan tagihan yang sama": {func(*models.Booking) {}, "http://pay/1", nil},
			"tagihannya belum jadi":            {func(*models.Booking) {}, "", ErrStillCreating},
			"jadwal lain":                      {func(b *models.Booking) { b.EndTime = end.Add(time.Hour) }, "", ErrKeyReused},
			"sudah dibayar":                    {func(b *models.Booking) { b.Status = models.StatusConfirmed }, "", ErrPaymentClosed},
		} {
			t.Run(name, func(t *testing.T) {
				s, _, b := newService(t, world{})
				s.cfg.HoldDuration = 15 * time.Minute
				first := old
				tc.change(&first)
				s.repo = repeatStore{b: first, url: tc.url}
				out, err := s.Create(t.Context(), "cust", o)
				assert.ErrorIs(t, err, tc.want)
				if tc.want == nil {
					assert.Equal(t, []string{"b1", tc.url}, []string{out.Booking.ID, out.PaymentURL})
				}
				b.none(t)
			})
		}
	})
	t.Run("tagihan gagal melepas slot", func(t *testing.T) {
		s, store, b := newService(t, world{paymentBroken: true})
		store.On("Create", mock.Anything, mock.Anything).Return(nil)
		store.On("Cancel", "b1").Return(nil)
		_, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "", Start: start, End: end})
		assert.Error(t, err)
		b.none(t)
	})
}

// repeatStore menjawab seperti repository saat Idempotency-Key-nya sudah pernah dipakai.
type repeatStore struct {
	Store
	b   models.Booking
	url string
}

func (m repeatStore) Create(context.Context, models.Booking, models.PriceInput, time.Duration) (models.Booking, error) {
	return m.b, repository.ErrRepeated
}
func (m repeatStore) PaymentURL(context.Context, string) (string, error) { return m.url, nil }

// roomStore meniru constraint bookings_room_no_overlap: yang bentrok hanya jam yang beririsan di room yang sama.
type roomStore struct {
	Store
	saved []models.Booking
}

func (m *roomStore) Create(_ context.Context, b models.Booking, in models.PriceInput, _ time.Duration) (models.Booking, error) {
	b = priced(b, in)
	for _, x := range m.saved {
		if x.RoomID == b.RoomID && x.StartTime.Before(b.EndTime) && b.StartTime.Before(x.EndTime) {
			return b, repository.ErrOverlap
		}
	}
	b.ID = "b" + b.RoomID
	m.saved = append(m.saved, b)
	return b, nil
}

func (m *roomStore) SetPayment(context.Context, string, string, string) error { return nil }

func (m *roomStore) ByID(_ context.Context, id string) (models.Booking, error) {
	for _, b := range m.saved {
		if b.ID == id {
			return b, nil
		}
	}
	return models.Booking{}, repository.ErrNotFound
}

func (m *roomStore) Busy(_ context.Context, ids []string, _, _ time.Time, except string) (map[string][]models.Slot, error) {
	out := map[string][]models.Slot{}
	for _, b := range m.saved {
		if b.ID == except {
			continue
		}
		out[b.RoomID] = append(out[b.RoomID], models.Slot{StartTime: b.StartTime, EndTime: b.EndTime})
	}
	return out, nil
}

func TestBentrokPerRoom(t *testing.T) {
	s, _, _ := newService(t, world{rooms: []models.Room{
		{ID: "a", Name: "Room A", PricePerHour: 50_000, MinDurationHours: 1, DurationStepHours: 1},
		{ID: "b", Name: "Room B", PricePerHour: 80_000, MinDurationHours: 2, DurationStepHours: 1},
	}})
	store := &roomStore{}
	s.repo = store
	start, end := session(t, 2)

	a, err := s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "a", Start: start, End: end})
	require.NoError(t, err)
	b, err := s.Create(t.Context(), "lain", Order{SpaceID: "s1", RoomID: "b", Start: start, End: end})
	require.NoError(t, err, "room lain di jam yang sama tetap bisa dibooking")
	assert.Equal(t, []int64{100_000, 160_000}, []int64{a.Booking.SubtotalAmount, b.Booking.SubtotalAmount}, "harga mengikuti room")
	assert.Equal(t, "Ruang, Room A", a.Booking.SpaceTitle)
	_, err = s.Create(t.Context(), "lain", Order{SpaceID: "s1", RoomID: "a", Start: start.Add(time.Hour), End: end.Add(time.Hour)})
	assert.ErrorIs(t, err, repository.ErrOverlap)
	assert.Len(t, store.saved, 2)

	free := func(room string) (hours []int) {
		out, err := s.Availability(t.Context(), "s1", room, start.Format(time.DateOnly), 0, "", "cust")
		require.NoError(t, err)
		assert.Equal(t, room, out.RoomID)
		for _, x := range out.Slots {
			if x.Available {
				hours = append(hours, x.StartTime.Hour())
			}
		}
		return hours
	}
	assert.Equal(t, []int{9, 12, 13, 14, 15, 16, 17, 18, 19, 20}, free("a"))
	assert.Equal(t, []int{12, 13, 14, 15, 16, 17, 18, 19}, free("b"), "durasi minimalnya 2 jam")
	moving, err := s.Availability(t.Context(), "s1", "a", start.Format(time.DateOnly), 0, "ba", "cust")
	require.NoError(t, err)
	assert.True(t, moving.Slots[1].Available, "jam booking yang sedang dipindah dihitung kosong")
	for _, orang := range []string{"", "lain"} {
		out, err := s.Availability(t.Context(), "s1", "a", start.Format(time.DateOnly), 0, "ba", orang)
		require.NoError(t, err)
		assert.False(t, out.Slots[1].Available, "except_booking milik orang lain diabaikan")
	}
	today, err := s.Availability(t.Context(), "s1", "a", start.AddDate(0, 0, -2).Format(time.DateOnly), 0, "", "cust")
	require.NoError(t, err)
	for _, x := range today.Slots {
		assert.False(t, x.Available, "hari ini tidak bisa dibooking")
	}

	_, err = s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "", Start: start, End: end})
	assert.ErrorIs(t, err, models.ErrRoomRequired, "harganya berbeda, jadi tidak ditebak")
	_, err = s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "c", Start: start, End: end})
	assert.ErrorIs(t, err, models.ErrRoomNotFound)
	_, err = s.Create(t.Context(), "cust", Order{SpaceID: "s1", RoomID: "b", Start: start, End: start.Add(time.Hour)})
	assert.ErrorAs(t, err, &RuleError{})
}

func TestApplyPayment(t *testing.T) {
	pay := payment.Event{PaymentRef: "PAY-1", BookingID: "b1", Amount: 300_000, Status: "PAID"}
	t.Run("lunas", func(t *testing.T) {
		s, store, b := newService(t, world{})
		store.On("ApplyPayment", "b1", "PAY-1", int64(300_000), models.StatusConfirmed).Return(models.Booking{RenterID: "cust"}, true, nil)
		require.NoError(t, s.ApplyPayment(t.Context(), pay))
		got := []string{b.next(t).event, b.next(t).event}
		assert.ElementsMatch(t, []string{events.PaymentSucceeded, events.NotificationSend}, got)
	})
	t.Run("webhook berulang tidak mengirim event lagi", func(t *testing.T) {
		s, store, b := newService(t, world{})
		store.On("ApplyPayment", "b1", "PAY-1", int64(300_000), models.StatusConfirmed).Return(models.Booking{}, false, nil)
		require.NoError(t, s.ApplyPayment(t.Context(), pay))
		b.none(t)
	})
	t.Run("uang yang masuk setelah slot lepas menjadi saldo", func(t *testing.T) {
		late := models.Booking{ID: "b1", RenterID: "cust", TotalPrice: 300_000, Currency: "IDR", SpaceTitle: "Ruang", Status: models.StatusCancelled}
		var sent []string
		status := http.StatusOK
		s, store, b := newService(t, world{refund: func(body []byte, signature string) int {
			assert.True(t, payment.VerifySignature("rahasia-internal", body, signature))
			sent = append(sent, string(body))
			return status
		}})
		s.pay = payment.New(config.Config{AuthServiceURL: s.cfg.AuthServiceURL, JWTSecret: s.cfg.JWTSecret, Payment: config.Payment{Provider: "midtrans"}})
		store.On("ApplyPayment", "b1", "PAY-1", int64(300_000), models.StatusConfirmed).Return(late, false, repository.ErrState)
		require.NoError(t, s.ApplyPayment(t.Context(), pay))
		assert.Equal(t, events.RefundCredited, b.next(t).event)
		require.Len(t, sent, 1)
		assert.JSONEq(t, `{"user_id":"cust","booking_id":"b1","amount":300000,"currency":"IDR","description":"Ruang"}`, sent[0])

		status = http.StatusBadGateway
		assert.Error(t, s.ApplyPayment(t.Context(), pay), "gateway harus mengirim ulang webhook-nya")
		b.none(t)
	})
	t.Run("simulasi tidak menarik uang, jadi tidak ada refund", func(t *testing.T) {
		s, store, b := newService(t, world{refund: func([]byte, string) int { t.Error("tidak boleh refund"); return http.StatusOK }})
		store.On("ApplyPayment", "b1", "PAY-1", int64(300_000), models.StatusConfirmed).Return(models.Booking{}, false, repository.ErrState)
		assert.ErrorIs(t, s.ApplyPayment(t.Context(), pay), repository.ErrState)
		b.none(t)
	})
	t.Run("status asing", func(t *testing.T) {
		s, _, _ := newService(t, world{})
		assert.ErrorAs(t, s.ApplyPayment(t.Context(), payment.Event{Status: "LUNAS"}), &RuleError{})
	})
}

func TestSignature(t *testing.T) {
	body := []byte(`{"status":"PAID"}`)
	assert.True(t, payment.VerifySignature("kunci", body, payment.Sign("kunci", body)))
	assert.False(t, payment.VerifySignature("kunci", body, payment.Sign("kunci-lain", body)))
	assert.False(t, payment.VerifySignature("kunci", []byte(`{"status":"FAILED"}`), payment.Sign("kunci", body)))
	assert.False(t, payment.VerifySignature("kunci", body, ""))
}

func (m *storeMock) VoidedCandidates(context.Context) ([]string, error) { return nil, nil }
func (m *storeMock) MarkBalanceVoided(context.Context, string) error    { return nil }

func (s *storeMock) AccessNotes(context.Context, []string) (map[string]string, error) { return nil, nil }

func (s *storeMock) Billings(context.Context, []string) (map[string]models.Billing, error) { return nil, nil }

// Test tarif memakai PPN menyala; bawaan sistemnya mati.
func (m *storeMock) PPN(context.Context) (bool, error) { return true, nil }
func (repeatStore) PPN(context.Context) (bool, error) { return true, nil }
func (*roomStore) PPN(context.Context) (bool, error) { return true, nil }
