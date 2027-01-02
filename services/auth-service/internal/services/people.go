package services

import "context"

// Person adalah data akun yang boleh diketahui inbox-service.
type Person struct {
	ID               string  `json:"id"`
	FullName         string  `json:"full_name"`
	Role             string  `json:"role"`
	DisplayName      *string `json:"display_name"`
	OwnerDisplayName *string `json:"owner_display_name"`
	AvatarURL        *string `json:"avatar_url"`
	IsActive         bool    `json:"is_active"`
}

// People mengembalikan akun yang ada dari daftar ID.
func (a *Auth) People(ctx context.Context, ids []string) ([]Person, error) {
	users, err := a.users.Accounts(ctx, ids)
	out := make([]Person, len(users))
	for i, u := range users {
		out[i] = Person{u.ID, u.FullName, u.Role, u.DisplayName, u.OwnerDisplayName, u.AvatarURL, u.IsActive}
	}
	return out, err
}

// Admins mengembalikan admin yang aktif, penerima notifikasi untuk admin.
func (a *Auth) Admins(ctx context.Context) ([]Person, error) {
	users, err := a.users.ActiveAdmins(ctx)
	out := make([]Person, len(users))
	for i, u := range users {
		out[i] = Person{u.ID, u.FullName, u.Role, u.DisplayName, u.OwnerDisplayName, u.AvatarURL, u.IsActive}
	}
	return out, err
}
