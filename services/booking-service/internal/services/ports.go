package services

import (
	"context"
	"time"

	"lockinspace/booking-service/internal/models"
)

// Store adalah penyimpanan booking. Implementasinya repository.Bookings; unit test memakai mock.
type Store interface {
	Create(ctx context.Context, b models.Booking, buffer time.Duration) (models.Booking, error)
	ByID(ctx context.Context, id string) (models.Booking, error)
	ByRenter(ctx context.Context, renterID string) ([]models.Booking, error)
	SetPaymentRef(ctx context.Context, id, ref string) error
	Cancel(ctx context.Context, id string) error
	ApplyPayment(ctx context.Context, id, ref string, amount int64, currency, status string) (b models.Booking, changed bool, err error)
	Busy(ctx context.Context, spaceIDs []string, from, to time.Time) (map[string][]models.Slot, error)

	Cancellation(ctx context.Context, id string) (models.CancellationDetail, error)
	PendingAdmin(ctx context.Context) ([]models.CancellationDetail, error)
	CancellationsBySpaces(ctx context.Context, spaceIDs []string) ([]models.CancellationDetail, error)
	LatestCancellations(ctx context.Context, bookingIDs []string) (map[string]*models.Cancellation, error)
	RequestCancellation(ctx context.Context, in models.Cancellation) (models.Cancellation, error)
	Resolve(ctx context.Context, d models.CancellationDetail, responder, actorID string, approve bool) (models.Cancellation, error)
	UncreditedRefunds(ctx context.Context) ([]models.Refund, error)
	MarkRefundCredited(ctx context.Context, cancellationID string) (first bool, err error)
	EscalateFor(ctx context.Context, userID string, ownedSpaces []string) ([]models.CancellationDetail, error)

	Stats(ctx context.Context, spaceIDs []string) (map[string]models.SpaceStats, error)
	Finance(ctx context.Context, spaceIDs []string) (models.Finance, error)
}

// Publisher mengirim event ke service lain. Implementasinya events.Client.
type Publisher interface {
	Publish(ctx context.Context, eventType string, data any) error
}
