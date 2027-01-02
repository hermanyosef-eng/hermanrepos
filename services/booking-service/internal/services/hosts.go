package services

import (
	"context"
	"errors"

	"lockinspace/booking-service/internal/models"
)

// ErrHostKYC: event dan experience baru boleh tayang setelah identitas penyelenggaranya disetujui.
var ErrHostKYC = errors.New("identitas penyelenggara belum terverifikasi")

// requireVerifiedHost menanyai auth-service saat itu juga, jadi persetujuan KYC yang baru saja diberikan langsung berlaku.
func (s *Bookings) requireVerifiedHost(ctx context.Context, hostID string) error {
	users, err := s.users(ctx, hostID)
	if err != nil {
		return err
	}
	if !users[hostID].KYCVerified {
		return ErrHostKYC
	}
	return nil
}

func (s *Bookings) community(ctx context.Context, id, userID string) (out models.CommunityRef, err error) {
	_, err = s.get(ctx, s.cfg.AuthServiceURL+"/internal/communities/"+id+"?user_id="+userID, &out)
	return out, err
}
