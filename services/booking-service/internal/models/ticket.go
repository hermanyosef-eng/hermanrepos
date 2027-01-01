package models

import "time"

const (
	MaxTicketTypes = 10
	// TicketLimit: tiket paling banyak per akun untuk satu event.
	TicketLimit = 5

	TicketPending   = "PENDING"
	TicketPaid      = "PAID"
	TicketCancelled = "CANCELLED"
	TicketRefunded  = "REFUNDED"
)

// DefaultTicketCommission: persen bagian LockinSpace dari harga tiket, bisa diubah superadmin. Pembeli tidak dikenai biaya
// apa pun di atas harganya.
const DefaultTicketCommission = 20

type TicketInput struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Quota int    `json:"quota"`
	Day   string `json:"day"` // "2027-02-06"; kosong berarti berlaku semua hari
}

type TicketType struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Quota int    `json:"quota"`
	Sold  int    `json:"sold"`
	Day   string `json:"day"`
	// Open: sedang dijual (periode penjualan dan tanggalnya belum lewat).
	Open bool `json:"open"`
}

// TicketSale adalah jenis tiket beserta event-nya, untuk dibeli.
type TicketSale struct {
	TicketType
	EventID, EventTitle, OrganizerRole, Currency string
	CommissionPct                                int
}

type TicketOrder struct {
	ID         string    `json:"id"`
	EventID    string    `json:"-"`
	TypeID     string    `json:"-"`
	BuyerID    string    `json:"-"`
	Quantity   int       `json:"quantity"`
	Total      int64     `json:"total"`
	Commission int64     `json:"-"`
	Net        int64     `json:"-"`
	Currency   string    `json:"currency"`
	Method     string    `json:"payment_method"`
	PaymentRef string    `json:"-"`
	PaymentURL string    `json:"payment_url,omitempty"`
	Status     string    `json:"status"`
	EventTitle string    `json:"event_title"`
	TypeName   string    `json:"type_name"`
	Slug       string    `json:"slug"`
	Venue      string    `json:"venue"`
	City       string    `json:"city"`
	Timezone   string    `json:"timezone"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	// Codes adalah isi QR, satu per tiket; baru ada sesudah lunas.
	Codes []string `json:"codes"`
	Day   string   `json:"day"`
	// Sesi yang dipilih; kosong untuk event tanpa sesi.
	SessionID    string `json:"-"`
	SessionName  string `json:"session_name"`
	SessionStart string `json:"session_start"`
	SessionEnd   string `json:"session_end"`
}

// NewTicketOrder menghitung tagihan. Event buatan admin seluruhnya milik LockinSpace.
func NewTicketOrder(s TicketSale, buyerID string, quantity int, method string) TicketOrder {
	o := TicketOrder{EventID: s.EventID, TypeID: s.ID, BuyerID: buyerID, Quantity: quantity, Total: s.Price * int64(quantity), Currency: s.Currency,
		Method: method, EventTitle: s.EventTitle, TypeName: s.Name}
	o.Commission = Fraction(float64(s.CommissionPct) / 100).Of(o.Total)
	if s.OrganizerRole != RoleSpaceowner {
		o.Commission = o.Total
	}
	o.Net = o.Total - o.Commission
	if o.Total == 0 {
		o.Method = ""
	}
	return o
}

// ScanResult adalah jawaban untuk petugas di pintu. Sengaja tanpa data pembeli.
type ScanResult struct {
	EventTitle string    `json:"event_title"`
	TypeName   string    `json:"type_name"`
	Timezone   string    `json:"timezone"`
	Already    bool      `json:"already_scanned"` // sudah masuk hari ini; ScannedAt jam scan pertamanya
	ScannedAt  time.Time `json:"scanned_at"`
}

// TicketDay mengembalikan tanggal acara yang berlaku sekarang. ok false: tiket ini tidak berlaku hari ini. day kosong berarti
// tiket terusan, berlaku sekali tiap hari acara.
func TicketDay(now, start, end time.Time, timezone, day string) (today string, ok bool) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return "", false
	}
	today = now.In(loc).Format(time.DateOnly)
	ok = today >= start.In(loc).Format(time.DateOnly) && today <= end.In(loc).Format(time.DateOnly) && (day == "" || day == today)
	return today, ok
}
