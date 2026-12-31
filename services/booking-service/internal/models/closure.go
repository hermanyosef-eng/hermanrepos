package models

import "time"

// Closure adalah status operasional ruangan dari space-service. Tanggalnya "YYYY-MM-DD" waktu setempat; kosong berarti tanpa batas.
type Closure struct {
	Status      string `json:"status"`
	ClosedFrom  string `json:"closed_from"`
	ClosedUntil string `json:"closed_until"`
}

// Blocks: apakah ruangan tidak menerima booking di salah satu tanggal yang dipakai [start, end). Keduanya sudah waktu setempat.
func (c Closure) Blocks(start, end time.Time) bool {
	if c.Status == "" || c.Status == "AVAILABLE" {
		return false
	}
	first, last := start.Format(time.DateOnly), end.Add(-time.Nanosecond).Format(time.DateOnly)
	return (c.ClosedFrom == "" || c.ClosedFrom <= last) && (c.ClosedUntil == "" || first <= c.ClosedUntil)
}

// BookedTime adalah jadwal satu booking, tanpa data penyewanya.
type BookedTime struct {
	ID        string    `json:"id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}
