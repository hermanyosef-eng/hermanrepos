// Package models berisi bentuk jawaban OCR. Nama field JSON-nya harus sama dengan KTPData di auth-service.
package models

type KTPDetails struct {
	BirthPlace    string `json:"birth_place,omitempty" binding:"max=200"`
	BirthDate     string `json:"birth_date,omitempty" binding:"max=10"` // YYYY-MM-DD
	Gender        string `json:"gender,omitempty" binding:"max=1"`      // M atau F
	RTRW          string `json:"rt_rw,omitempty" binding:"max=200"`
	Village       string `json:"village,omitempty" binding:"max=200"`
	District      string `json:"district,omitempty" binding:"max=200"`
	City          string `json:"city,omitempty" binding:"max=200"`
	Province      string `json:"province,omitempty" binding:"max=200"`
	MaritalStatus string `json:"marital_status,omitempty" binding:"max=200"`
	Occupation    string `json:"occupation,omitempty" binding:"max=200"`
}

type KTPData struct {
	IDNumber string `json:"id_number"`
	Name     string `json:"name"`
	Address  string     `json:"address"`
	Details  KTPDetails `json:"details"`
}
