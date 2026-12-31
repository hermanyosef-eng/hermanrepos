package models

// RoomAccessNote adalah catatan akses bawaan satu ruangan.
type RoomAccessNote struct {
	RoomID string `json:"room_id"`
	Note   string `json:"note"`
}
