package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
)

var ErrBookingNotFound = errors.New("booking tidak ditemukan")

// Bookings membaca booking dari booking-service.
type Bookings struct {
	baseURL, token string
	client         *http.Client
}

func NewBookings(baseURL, token string) *Bookings {
	return &Bookings{baseURL, token, &http.Client{Timeout: 5 * time.Second}}
}

func (b *Bookings) Get(ctx context.Context, id string) (models.BookingRef, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.baseURL+"/internal/bookings/"+url.PathEscape(id), nil)
	if err != nil {
		return models.BookingRef{}, err
	}
	req.Header.Set(middleware.InternalHeader, b.token)
	res, err := b.client.Do(req)
	if err != nil {
		return models.BookingRef{}, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return models.BookingRef{}, ErrBookingNotFound
	default:
		return models.BookingRef{}, fmt.Errorf("booking-service membalas %s", res.Status)
	}
	var body struct {
		Data models.BookingRef `json:"data"`
	}
	err = json.NewDecoder(res.Body).Decode(&body)
	return body.Data, err
}

// Popular mengembalikan ID space yang paling banyak dibooking, terbanyak dulu.
func (b *Bookings) Popular(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.baseURL+"/internal/popular-spaces", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(middleware.InternalHeader, b.token)
	res, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("booking-service membalas %s", res.Status)
	}
	var body struct {
		Data []string `json:"data"`
	}
	err = json.NewDecoder(res.Body).Decode(&body)
	return body.Data, err
}
