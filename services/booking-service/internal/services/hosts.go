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

// stillLeads: nama komunitas hanya dipakai kalau penyelenggaranya masih memimpin komunitas yang tayang saat disetujui.
func (s *Bookings) stillLeads(ctx context.Context, communityID, userID string) (bool, error) {
	c, err := s.community(ctx, communityID, userID)
	return err == nil && c.Approved && c.Leader, err
}

// ErrNotCommunityLeader: daftar ini hanya untuk pendiri dan leader komunitasnya.
var ErrNotCommunityLeader = errors.New("bukan leader komunitas")

func (s *Bookings) CommunityListings(ctx context.Context, communityID, userID string) ([]models.CommunityListing, error) {
	c, err := s.community(ctx, communityID, userID)
	if err != nil {
		return nil, err
	}
	if !c.Leader {
		return nil, ErrNotCommunityLeader
	}
	return s.repo.CommunityListings(ctx, communityID)
}
