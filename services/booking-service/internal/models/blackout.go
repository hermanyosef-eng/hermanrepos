package models

import "time"

// Blackout adalah jadwal yang ditutup owner.
type Blackout struct {
	ID        string    `json:"id"`
	SpaceID   string    `json:"space_id"`
	RoomID    string    `json:"room_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Reason    string    `json:"reason"`
}
