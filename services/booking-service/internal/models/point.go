package models

// ValidPoint: koordinat diisi berdua atau tidak sama sekali.
func ValidPoint(lat, lng *float64) bool {
	if lat == nil || lng == nil {
		return lat == nil && lng == nil
	}
	return *lat >= -90 && *lat <= 90 && *lng >= -180 && *lng <= 180
}
