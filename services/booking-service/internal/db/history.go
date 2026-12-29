package db

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// setActor memberi tahu trigger riwayat siapa yang sedang bekerja. user_id dan role diisi middleware auth di gin.Context;
// tanpa keduanya perubahan tercatat sebagai sistem. Koneksi hanya disetel ulang kalau pelakunya berganti.
func setActor(ctx context.Context, conn *pgx.Conn) (bool, error) {
	id, _ := ctx.Value("user_id").(string)
	role, _ := ctx.Value("role").(string)
	actor := ""
	if id != "" {
		actor = id + "|" + role
	}
	data := conn.PgConn().CustomData()
	if old, _ := data["actor"].(string); old == actor {
		return true, nil
	}
	if _, err := conn.Exec(ctx, `SELECT set_config('app.actor', $1, false)`, actor); err != nil {
		return false, err
	}
	data["actor"] = actor
	return true, nil
}
