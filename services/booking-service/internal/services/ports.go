package services

import (
	"context"
	"time"

	"lockinspace/booking-service/internal/calendar"
	"lockinspace/booking-service/internal/models"
)

// Store adalah penyimpanan booking. Implementasinya repository.Bookings; unit test memakai mock.
type Store interface {
	Charges(ctx context.Context, bookingID string) ([]models.Charge, error)
	Charge(ctx context.Context, id string) (models.Charge, error)
	AddCharge(ctx context.Context, c models.Charge) (models.Charge, error)
	SetChargePayment(ctx context.Context, id, ref, url string) error
	CancelCharge(ctx context.Context, id string) error
	ApplyCharge(ctx context.Context, id, ref string, amount int64, currency string, paid bool, buffer func(models.Booking) time.Duration) (models.Charge, models.Booking, bool, error)
	RejectCharge(ctx context.Context, ownerID, id string) (models.Charge, error)
	ServeCharge(ctx context.Context, ownerID, id string) error
	OwnerOrders(ctx context.Context, ownerID string) ([]models.OwnerOrder, error)
	OwnerPackages(ctx context.Context, ownerID string) ([]models.Package, error)
	SpacePackages(ctx context.Context, spaceID string) ([]models.Package, error)
	Package(ctx context.Context, id string) (models.Package, error)
	CreatePackage(ctx context.Context, p models.Package) (models.Package, error)
	SetPackageActive(ctx context.Context, ownerID, id string, active bool) error
	CommissionFor(ctx context.Context, ownerID, currency string) (models.Rate, error)
	Purchase(ctx context.Context, id string) (models.Purchase, error)
	Purchases(ctx context.Context, renterID string) ([]models.Purchase, error)
	BookingPurchase(ctx context.Context, bookingID string) (models.Purchase, error)
	AddPurchase(ctx context.Context, p models.Purchase, key string) (models.Purchase, error)
	SetPurchasePayment(ctx context.Context, id, ref, url string) error
	CancelPurchase(ctx context.Context, id string) error
	ApplyPurchase(ctx context.Context, id, ref string, amount int64, currency string, paid bool) (models.Purchase, bool, error)
	ExpiredPurchases(ctx context.Context) ([]models.Purchase, error)
	ClosePurchase(ctx context.Context, id string, used int, refund, ownerNet int64) error
	UncreditedPurchases(ctx context.Context) ([]models.Purchase, error)
	MarkPurchaseCredited(ctx context.Context, id string) error
	CreateFromPackage(ctx context.Context, b models.Booking, purchaseID, voucherCode string, buffer time.Duration) (models.Booking, error)
	ExtendFromPackage(ctx context.Context, id, purchaseID string, hours int, buffer time.Duration) (models.Booking, error)
	UncreditedCharges(ctx context.Context) ([]models.Refund, error)
	MarkChargeCredited(ctx context.Context, id string) (bool, error)
	Billings(ctx context.Context, bookingIDs []string) (map[string]models.Billing, error)
	SetBilling(ctx context.Context, bookingID string, b models.Billing) (changed bool, err error)
	AccessNotes(ctx context.Context, bookingIDs []string) (map[string]string, error)
	RoomAccessNotes(ctx context.Context, spaceID string) ([]models.RoomAccessNote, error)
	SetRoomAccessNote(ctx context.Context, spaceID, roomID, note string) error
	SetBookingAccessNote(ctx context.Context, ownerID, bookingID, note string) (renterID, title string, err error)
	BookingAccessNote(ctx context.Context, ownerID, bookingID string) (string, error)
	Complainable(ctx context.Context, bookingID, renterID string) (int64, error)
	CreateComplaint(ctx context.Context, c models.Complaint) (string, error)
	Complaints(ctx context.Context, userID string) ([]models.Complaint, error)
	Complaint(ctx context.Context, id string) (models.Complaint, error)
	UpdateComplaint(ctx context.Context, before, after models.Complaint, entry models.ComplaintEntry) error
	DecideComplaint(ctx context.Context, id, adminID, status string, amount int64, note string, entry models.ComplaintEntry) error
	EscalateStale(ctx context.Context) error
	UncreditedComplaints(ctx context.Context) ([]models.Refund, error)
	MarkComplaintCredited(ctx context.Context, id string) (bool, error)
	Create(ctx context.Context, b models.Booking, in models.PriceInput, buffer time.Duration) (models.Booking, error)
	Quote(ctx context.Context, in models.PriceInput) (models.Price, error)
	ExpiredWithVoucher(ctx context.Context) ([]string, error)
	ByID(ctx context.Context, id string) (models.Booking, error)
	ClosureBookings(ctx context.Context, spaceID, roomID, from, until string) ([]models.BookedTime, error)
	AddBlackout(ctx context.Context, b models.Blackout) (models.Blackout, error)
	Blackouts(ctx context.Context, spaceID string) ([]models.Blackout, error)
	Blackout(ctx context.Context, id string) (models.Blackout, error)
	DeleteBlackout(ctx context.Context, id string) error
	ClaimReminders(ctx context.Context, now time.Time, warn time.Duration) ([]models.Reminder, error)
	PayoutsBetween(ctx context.Context, from, to time.Time) ([]models.Payout, error)
	Archive(ctx context.Context, before time.Time) (int64, error)
	ArchivedBookings(ctx context.Context) ([]models.Booking, error)
	ArchivedPayouts(ctx context.Context) ([]models.Payout, error)
	ByRenter(ctx context.Context, renterID string) ([]models.Booking, error)
	SetPayment(ctx context.Context, id, ref, url string) error
	PaymentURL(ctx context.Context, id string) (string, error)
	Cancel(ctx context.Context, id string) error
	VoidedCandidates(ctx context.Context) ([]string, error)
	MarkBalanceVoided(ctx context.Context, id string) error
	ApplyPayment(ctx context.Context, id, ref string, amount int64, currency, status string) (b models.Booking, changed bool, err error)
	Busy(ctx context.Context, roomIDs []string, from, to time.Time, except string) (map[string][]models.Slot, error)
	Reschedule(ctx context.Context, b models.Booking, start, end time.Time, buffer time.Duration) (models.Booking, error)
	CheckinToken(ctx context.Context, id string) (string, error)
	ByCheckinToken(ctx context.Context, token string) (models.Booking, error)
	CheckIn(ctx context.Context, id, actorID string) (b models.Booking, first bool, err error)
	// PaidBetween: booking lunas di satu space yang berlangsung di antara from dan to, urut jam mulai.
	PaidBetween(ctx context.Context, spaceID string, from, to time.Time) ([]models.Booking, error)
	CompleteFinished(ctx context.Context) (int64, error)
	ActiveInRoom(ctx context.Context, roomID string, since time.Time) ([]models.Booking, error)

	CancelByRenter(ctx context.Context, b models.Booking, s models.Settlement, reason string) (cancellationID string, err error)
	Cancellation(ctx context.Context, id string) (models.CancellationDetail, error)
	PendingAdmin(ctx context.Context) ([]models.CancellationDetail, error)
	CancellationsByOwner(ctx context.Context, ownerID string) ([]models.CancellationDetail, error)
	LatestCancellations(ctx context.Context, bookingIDs []string) (map[string]*models.Cancellation, error)
	RequestCancellation(ctx context.Context, in models.Cancellation) (models.Cancellation, error)
	Resolve(ctx context.Context, d models.CancellationDetail, responder, actorID string, approve bool, note string) (models.Cancellation, error)
	UncreditedRefunds(ctx context.Context) ([]models.Refund, error)
	MarkRefundCredited(ctx context.Context, cancellationID string) (first bool, err error)
	EscalateFor(ctx context.Context, userID string) ([]models.CancellationDetail, error)

	Stats(ctx context.Context, ownerID string) (map[string]models.SpaceStats, error)
	Finance(ctx context.Context, ownerID string) (models.Finance, error)
	SpacesWithoutOwner(ctx context.Context) ([]string, error)
	SetOwner(ctx context.Context, spaceID, ownerID string) error

	PayoutBalances(ctx context.Context, ownerID string) ([]models.PayoutBalance, error)
	CreatePayout(ctx context.Context, p models.Payout) (models.Payout, error)
	DecidePayout(ctx context.Context, id, adminID string, d models.PayoutDecision) (models.Payout, error)
	Payouts(ctx context.Context, ownerID, status string) ([]models.Payout, error)
	Obligations(ctx context.Context, userID string) (models.Obligations, error)
	HasPaidBooking(ctx context.Context, renterID, ownerID string) (bool, error)

	OwnerMonths(ctx context.Context, ownerID, firstMonth string) ([]models.CurrencyMonth, error)
	BookedHours(ctx context.Context, ownerID string) (map[string]float64, error)
	StartHours(ctx context.Context, ownerID, firstMonth string) (map[int]int64, error)
	PlatformTotals(ctx context.Context) ([]models.PlatformTotals, error)
	PlatformMonths(ctx context.Context, firstMonth string) ([]models.PlatformMonth, error)
	TopVouchers(ctx context.Context, limit int) ([]models.VoucherUse, error)

	VoucherByCode(ctx context.Context, code string) (models.Voucher, error)
	PublicVouchers(ctx context.Context, currencies []string) ([]models.Voucher, error)
	SavedVouchers(ctx context.Context, userID string) ([]models.Voucher, error)
	ActivationOwners(ctx context.Context, ids []string) (map[string][]string, error)
	SaveForUser(ctx context.Context, userID, code string) error
	Unsave(ctx context.Context, userID, code string) error
	Vouchers(ctx context.Context, role, userID string) ([]models.Voucher, error)
	Voucher(ctx context.Context, role, userID, id string) (models.Voucher, error)
	SaveVoucher(ctx context.Context, role, userID, id string, in models.VoucherInput) (models.Voucher, error)
	DeleteVoucher(ctx context.Context, role, userID, id string) error
	PlatformVouchers(ctx context.Context, ownerID string, currencies []string) ([]models.Voucher, error)
	ActivateVoucher(ctx context.Context, ownerID, id string, on bool, currencies []string) error

	Tiers(ctx context.Context, currency string) ([]models.CommissionTier, error)
	SaveTiers(ctx context.Context, in models.TiersInput) error
	OwnerTiers(ctx context.Context, ownerID, fallback string) ([]models.TierStatus, error)
	ReportTotals(ctx context.Context, ownerID string, month time.Time) ([]models.ReportTotals, error)
	ReportRows(ctx context.Context, ownerID string, month time.Time, limit int) ([]models.ReportRow, error)
	CreateEvent(ctx context.Context, e models.Event) (models.Event, error)
	PublicEvents(ctx context.Context, date string, limit, offset int) ([]models.Event, int, error)
	PublicEvent(ctx context.Context, slug string) (models.Event, error)
	Events(ctx context.Context, organizerID string) ([]models.Event, error)
	EventOrganizer(ctx context.Context, id string) (string, string, error)
	CanExtend(ctx context.Context, id string, end time.Time, buffer time.Duration) error
	SetHostActive(ctx context.Context, userID string, active bool) error
	EventCommunity(ctx context.Context, id string) (string, error)
	DetachEventCommunity(ctx context.Context, id string) error
	CommunityListings(ctx context.Context, communityID string) ([]models.CommunityListing, error)
	ReviewEvent(ctx context.Context, id, adminID, note string) (models.Event, error)
	PinEvent(ctx context.Context, id string, pinned bool) error
	DeleteEvent(ctx context.Context, id, organizerID string) error
	TicketSale(ctx context.Context, typeID string) (models.TicketSale, error)
	AddTicketOrder(ctx context.Context, o models.TicketOrder, key string) (models.TicketOrder, error)
	TicketOrder(ctx context.Context, id string) (models.TicketOrder, error)
	MyTickets(ctx context.Context, buyerID string) ([]models.TicketOrder, error)
	SetTicketPayment(ctx context.Context, id, ref, url string) error
	CancelTicketOrder(ctx context.Context, id string) error
	ExpireTicketOrders(ctx context.Context) error
	IssueFreeTickets(ctx context.Context, id string) error
	ApplyTicketPayment(ctx context.Context, id, ref string, amount int64, currency string, paid bool) (models.TicketOrder, bool, error)
	UncreditedTickets(ctx context.Context) ([]models.TicketOrder, error)
	MarkTicketCredited(ctx context.Context, id string) error
	EventDocument(ctx context.Context, eventID, file, userID string, admin bool) (string, error)
	EventDocumentFiles(ctx context.Context, eventID string) ([]string, error)
	TicketCommission(ctx context.Context) (int, error)
	SetTicketCommission(ctx context.Context, pct int, adminID string) error
	ScanTicket(ctx context.Context, code, organizerID, actorID string) (models.ScanResult, error)
	CancelEvent(ctx context.Context, id, adminID, reason string) (models.Event, []string, error)
	TicketRevenue(ctx context.Context, month time.Time) ([]models.TicketRevenue, error)
	PopularSpaces(ctx context.Context, limit int) ([]string, error)
	PPN(ctx context.Context) (bool, error)
	SetPPN(ctx context.Context, on bool, adminID string) error
	TaxEntries(ctx context.Context, zone string) ([]models.TaxEntry, error)
	Remittances(ctx context.Context) ([]models.Remittance, error)
	AddRemittance(ctx context.Context, m models.Remittance, adminID, zone string) error
	VoidRemittance(ctx context.Context, id string) error
	JoinWaitlist(ctx context.Context, w models.Waitlist) error
	Waitlist(ctx context.Context, userID string) ([]models.Waitlist, error)
	LeaveWaitlist(ctx context.Context, userID, id string) error
	PruneWaitlist(ctx context.Context) error
	OfferWaitlist(ctx context.Context, id string) (bool, error)
	SaveCalendar(ctx context.Context, c models.RoomCalendar) error
	DeleteCalendar(ctx context.Context, roomID string) error
	Calendars(ctx context.Context, spaceID string) ([]models.RoomCalendar, error)
	StaleCalendars(ctx context.Context) ([]models.RoomCalendar, error)
	ReplaceImported(ctx context.Context, c models.RoomCalendar, busy []calendar.Busy, failed bool) error
}

// Publisher mengirim event ke service lain. Implementasinya events.Client.
type Publisher interface {
	Publish(ctx context.Context, eventType string, data any) error
}
