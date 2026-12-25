package services

import "context"

// Logout mencabut access token dan refresh token satu perangkat. Sesi di perangkat lain tetap berlaku.
// Token yang tidak valid atau sudah kedaluwarsa dilewati, karena memang tidak bisa dipakai lagi.
func (a *Auth) Logout(ctx context.Context, access, refresh string) error {
	for _, t := range []struct{ raw, typ string }{{access, typeAccess}, {refresh, typeRefresh}} {
		cl, err := a.parse(t.raw, t.typ)
		if err != nil {
			continue
		}
		if err := a.users.RevokeToken(ctx, hashToken(t.raw), cl.ExpiresAt.Time); err != nil {
			return err
		}
	}
	return nil
}
