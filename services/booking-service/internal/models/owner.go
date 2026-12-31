package models

import "time"

// MyBooking adalah booking milik customer beserta status space dan permintaan pembatalan terakhirnya.
type MyBooking struct {
	Booking
	// Kosong jika space tidak bisa dibuka (diturunkan admin) atau space-service sedang tidak merespons.
	SpaceSlug      string        `json:"space_slug"`
	SpaceAvailable bool          `json:"space_available"`
	SpaceServing   bool          `json:"space_serving"` // masih melayani booking yang sudah ada; juga true saat dijeda
	SpaceAddress   string        `json:"space_address"`
	Cancellation   *Cancellation `json:"cancellation"`
	// CanReschedule dan CancelQuote dihitung saat daftar ini dimuat. CancelQuote kosong kalau booking tidak bisa dibatalkan sendiri.
	CanReschedule bool        `json:"can_reschedule"`
	CancelQuote   *Settlement `json:"cancel_quote"`
	CanReview     bool        `json:"can_review"` // sudah selesai dan belum diulas
	// PayableUntil null kalau booking tidak sedang menunggu pembayaran, atau batas waktunya sudah lewat.
	PayableUntil *time.Time `json:"payable_until"`
	// HostContact null kalau kontaknya belum boleh dilihat atau tidak diisi.
	HostContact *HostContact `json:"host_contact"`
	// AccessNote (kode pintu dan petunjuk masuk) hanya terisi selama booking lunas dan masih berjalan.
	AccessNote string `json:"access_note"`
	Billing    Billing `json:"billing"`
	CanBill    bool    `json:"can_bill"`
	// Masih boleh memesan tambahan: lunas dan lebih dari 30 menit sebelum selesai.
	CanOrder   bool    `json:"can_order"`
}

// HostContact adalah kontak resmi brand. Phone adalah nomor lokasi space, atau nomor brand kalau lokasinya tidak punya.
type HostContact struct {
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// ShowsContact: kontak host hanya terbuka selama booking-nya lunas dan masih berjalan, supaya transaksi tidak pindah ke luar LockinSpace.
func (b Booking) ShowsContact() bool {
	return b.PaidAt != nil && (b.Status == StatusConfirmed || b.Status == StatusCheckedIn)
}

// SpaceSummary adalah data ringkas space dari space-service.
type SpaceSummary struct {
	ID          string `json:"id"`
	OwnerID     string `json:"provider_id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	IsActive    bool   `json:"is_active"`
	IsAvailable bool   `json:"is_available"`
	IsServing   bool   `json:"is_serving"`
	Views       int64  `json:"views"`
	Address     string `json:"address"`
	ContactPhone string `json:"contact_phone"`
}

// UserInfo adalah nama dan status akun dari auth-service.
type UserInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	// PublicName adalah nama aliasnya, untuk yang tidak perlu tahu nama asli.
	PublicName string `json:"public_name"`
	IsActive   bool   `json:"is_active"`
	// Syarat menerima payout.
	KYCVerified bool `json:"kyc_verified"`
	// Kontak brand, bukan telepon dan email pribadinya.
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
}

// SpaceStats: TotalBookings menghitung booking yang dibayar dan tidak dibatalkan.
type SpaceStats struct {
	TotalBookings        int64 `json:"total_bookings"`
	ActiveBookings       int64 `json:"active_bookings"`
	PendingCancellations int64 `json:"pending_cancellations"`
}

type SpaceAnalytics struct {
	SpaceID string `json:"space_id"`
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Views   int64  `json:"views"`
	SpaceStats
}

type Analytics struct {
	TotalViews int64 `json:"total_views"`
	SpaceStats
	Spaces []SpaceAnalytics `json:"spaces"`
	Performance
}

const (
	PayoutHeld     = "HELD"     // sesi belum selesai, pembatalannya belum diputuskan, atau identitas owner belum terverifikasi
	PayoutReady    = "READY"    // sesi selesai, uang menjadi hak owner
	PayoutRefunded = "REFUNDED" // dibatalkan tanpa denda, jadi tidak ada bagian owner
)

// Transaction adalah satu booking yang pernah dibayar.
type Transaction struct {
	BookingID          string    `json:"booking_id"`
	SpaceID            string    `json:"space_id"`
	SpaceTitle         string    `json:"space_title"`
	CustomerID         string    `json:"-"`
	CustomerName       string    `json:"customer_name"`
	StartTime          time.Time `json:"start_time"`
	EndTime            time.Time `json:"end_time"`
	DurationHours      int       `json:"duration_hours"`
	Amount             int64     `json:"amount"` // pendapatan bersih owner, atau uang yang dikembalikan kalau REFUNDED
	Penalty            int64     `json:"cancel_penalty_amount"` // lebih dari 0 berarti booking batal dan Amount adalah dendanya
	Currency           string    `json:"currency"`
	Timezone           string    `json:"timezone"`
	PaymentRef         *string   `json:"payment_ref"`
	PayoutStatus       string    `json:"payout_status"`
	CancellationStatus *string   `json:"cancellation_status"` // permintaan terakhir, jika ada
	CreatedAt          time.Time `json:"created_at"`
}

// Totals adalah pendapatan bersih owner dalam satu mata uang, termasuk denda pembatalan. TotalRefunded adalah uang yang kembali ke customer, dan PendingPayout adalah bagiannya yang masih ditahan.
type Totals struct {
	Currency      string `json:"currency"`
	TotalRevenue  int64  `json:"total_revenue"`
	PendingPayout int64  `json:"pending_payout"`
	TotalRefunded int64  `json:"total_refunded"`
}

// Finance: mata uang berbeda tidak dijumlahkan, jadi totalnya satu baris per mata uang.
type Finance struct {
	Totals       []Totals      `json:"totals"`
	KYCVerified  bool          `json:"kyc_verified"` // false berarti semua payout ditahan
	Transactions []Transaction `json:"transactions"`
}
