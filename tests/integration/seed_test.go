//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Seed asli dijalankan dua kali di schema tersendiri, supaya space demonya tidak ikut terhitung di test lain.
func TestSeedDemo(t *testing.T) {
	require.NoError(t, execAll(t.Context(), schemaDSN("public"), `CREATE SCHEMA seed_auth`, `CREATE SCHEMA seed_space`))
	for range 2 {
		require.NoError(t, runSeed("auth-service", schemaDSN("seed_auth"), "seed_users.json"))
		require.NoError(t, runSeed("space-service", schemaDSN("seed_space"), "seed_data.json"))
	}
	conn, err := pgx.Connect(t.Context(), schemaDSN("public"))
	require.NoError(t, err)
	defer conn.Close(t.Context())

	rows, err := conn.Query(t.Context(), `SELECT s.slug, COALESCE(u.is_spaceowner AND u.is_active AND u.registered_country = s.country, false),
		(SELECT count(*) FROM seed_space.rooms r WHERE r.space_id = s.id AND r.is_active)
		FROM seed_space.spaces s LEFT JOIN seed_auth.users u ON u.id = s.provider_id`)
	require.NoError(t, err)
	type seeded struct {
		Slug       string
		ValidOwner bool
		Rooms      int
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[seeded])
	require.NoError(t, err)
	assert.Len(t, list, 8)
	for _, s := range list {
		assert.True(t, s.ValidOwner, s.Slug)
		assert.Equal(t, 1, s.Rooms, s.Slug)
	}
}

// Setelah admin menghapus semua artikel, publik dan admin sama-sama menerima [].
func TestBlogKosong(t *testing.T) {
	admin := superadmin(t)
	call(t, http.StatusCreated, http.MethodPost, "/admin/blog/posts", admin.Token,
		map[string]string{"title": "Artikel terakhir", "category": "pemberitahuan", "content": "<p>Isi</p>", "status": "PUBLISHED"})
	list := get[[]post](t, "/admin/blog/posts", admin.Token)
	require.NotEmpty(t, list)
	for _, p := range list {
		call(t, http.StatusOK, http.MethodDelete, "/admin/blog/posts/"+p.ID, admin.Token, nil)
	}
	assert.Equal(t, "[]", string(get[json.RawMessage](t, "/admin/blog/posts", admin.Token)))
	assert.Equal(t, "[]", string(get[json.RawMessage](t, "/blog/posts", "")))
}
