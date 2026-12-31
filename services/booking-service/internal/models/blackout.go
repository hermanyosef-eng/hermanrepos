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
	// Source "ical" berarti hasil impor: diubah lewat kalender asalnya, bukan dihapus di sini.
	Source string `json:"source"`
}

// RoomCalendar adalah kalender luar yang jadwal sibuknya menutup slot satu room. Alamatnya rahasia, jadi yang dikirim
// ke browser hanya nama host-nya.
type RoomCalendar struct {
	RoomID       string     `json:"room_id"`
	SpaceID      string     `json:"-"`
	Provider     string     `json:"provider"`
	URL          string     `json:"-"`
	Host         string     `json:"host"`
	Timezone     string     `json:"-"`
	LastSyncedAt *time.Time `json:"last_synced_at"`
	Failed       bool       `json:"failed"`
}
