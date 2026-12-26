package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

func (m *storeMock) LatestCancellations(context.Context, []string) (map[string]*models.Cancellation, error) {
	return nil, nil
}

// Kontak host hanya keluar untuk penyewa yang booking-nya lunas dan masih berjalan, di data booking maupun di E-Receipt.
func TestKontakHostSetelahBayar(t *testing.T) {
	paid, invoice := time.Now(), "INV-1"
	brand := world{brandPhone: "+62215550101", brandEmail: "halo@brand.test"}
	location := brand
	location.locationPhone = "+62225550202"
	full := &models.HostContact{Phone: "+62215550101", Email: "halo@brand.test"}
	for name, tc := range map[string]struct {
		status string
		paidAt *time.Time
		world  world
		want   *models.HostContact
	}{
		"lunas":                     {models.StatusConfirmed, &paid, brand, full},
		"sudah check-in":            {models.StatusCheckedIn, &paid, brand, full},
		"nomor lokasi didahulukan":  {models.StatusConfirmed, &paid, location, &models.HostContact{Phone: "+62225550202", Email: "halo@brand.test"}},
		"host tidak mengisi kontak": {models.StatusConfirmed, &paid, world{}, nil},
		"belum dibayar":             {models.StatusPending, nil, location, nil},
		"dibatalkan setelah lunas":  {models.StatusCancelled, &paid, location, nil},
		"sudah selesai":             {models.StatusCompleted, &paid, location, nil},
	} {
		t.Run(name, func(t *testing.T) {
			s, store, _ := newService(t, tc.world)
			b := models.Booking{ID: "b1", SpaceID: "s1", RenterID: "cust", OwnerID: "owner", Status: tc.status, PaidAt: tc.paidAt, Timezone: "Asia/Jakarta"}
			if tc.paidAt != nil {
				b.InvoiceNumber = &invoice
			}
			store.On("ByID", "b1").Return(b, nil)
			got, err := s.MineByID(t.Context(), "cust", "b1")
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.HostContact)

			_, err = s.MineByID(t.Context(), "lain", "b1")
			assert.ErrorIs(t, err, repository.ErrNotFound)

			r, err := s.Receipt(t.Context(), Actor{ID: "cust", Role: models.RoleCustomer}, "b1")
			if tc.paidAt == nil {
				assert.ErrorIs(t, err, ErrUnpaid)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, r.HostContact)
		})
	}
}
