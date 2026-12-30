//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Seed asli dijalankan dua kali di database, vhost, dan service tersendiri, supaya isinya tidak ikut terhitung di test lain.
// Setelah itu datanya dipakai lewat API seperti saat testing manual.
func TestSeedDemo(t *testing.T) {
	require.NoError(t, execAll(t.Context(), schemaDSN("public"), `CREATE SCHEMA seed_auth`, `CREATE SCHEMA seed_space`, `CREATE SCHEMA seed_booking`))
	host := testName + "_seed"
	rabbit, err := resetVhost(t.Context(), host)
	require.NoError(t, err)
	st, err := newStack(func(schema string) string { return schemaDSN("seed_" + schema) }, rabbit)
	require.NoError(t, err)
	// Akun default dari .env.example memakai username yang sama dengan simulasi, dan sudah dibuat sebelum seed-nya jalan.
	environ := st.environ
	st.environ = func(name string) []string {
		return append(environ(name), "ADMIN_USERNAME=admin", "ADMIN_PASSWORD=awal-admin-123", "SPACEOWNER_USERNAME=owner.kemang",
			"SPACEOWNER_PASSWORD=awal-owner-123", "CUSTOMER_USERNAME=customer1", "CUSTOMER_PASSWORD=awal-customer-123")
	}
	mainGateway := gatewayURL
	t.Cleanup(func() {
		gatewayURL = mainGateway
		st.stop()
		_ = vhost(context.Background(), http.MethodDelete, host)
	})

	// Urutannya sama dengan make seed: service berikutnya bertanya ke service sebelumnya yang sudah berjalan.
	files := []string{"seed_users.json", "seed_data.json", "simulation.json"}
	for i, file := range files {
		require.NoError(t, st.seed(serviceNames[i], file))
		require.NoError(t, st.start(t.Context(), serviceNames[i]))
	}
	require.NoError(t, st.start(t.Context(), "payment-mock-service", "api-gateway"))
	gatewayURL = st.base["api-gateway"]

	conn, err := pgx.Connect(t.Context(), schemaDSN("public"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	counts := func() map[string]int {
		out := map[string]int{}
		for _, table := range []string{"auth.users", "auth.kyc_verifications", "auth.user_bank_accounts", "space.space_categories", "space.spaces", "space.rooms",
			"space.space_reviews", "space.space_media", "space.home_banners", "space.blog_posts", "space.faq_items", "space.career_jobs", "booking.vouchers", "booking.voucher_activations",
			"booking.bookings", "booking.payout_requests", "booking.owner_wallets"} {
			var n int
			require.NoError(t, conn.QueryRow(t.Context(), `SELECT count(*) FROM seed_`+table).Scan(&n))
			out[table] = n
		}
		return out
	}
	owners := func() map[string]int {
		rows, err := conn.Query(t.Context(), `SELECT u.email, count(*)::int FROM seed_space.spaces s JOIN seed_auth.users u ON u.id = s.provider_id GROUP BY 1`)
		require.NoError(t, err)
		out := map[string]int{}
		var email string
		var n int
		_, err = pgx.ForEachRow(rows, []any{&email, &n}, func() error { out[email] = n; return nil })
		require.NoError(t, err)
		return out
	}
	wantOwners := map[string]int{"admin@lockinspace.test": 8, "owner.kemang@lockinspace.test": 1, "owner.bandung@lockinspace.test": 1}
	assert.Equal(t, wantOwners, owners())
	// Database lama: space demo masih milik provider@ dan deskripsinya belum berketerangan.
	_, err = conn.Exec(t.Context(), `UPDATE seed_space.spaces SET provider_id = '00000000-0000-4000-8000-000000000001',
		description = replace(description, 'Ini ruang contoh, bukan tempat sungguhan. ', '') WHERE slug = 'ruang-gema'`)
	require.NoError(t, err)
	first := counts()
	for i, file := range files {
		require.NoError(t, st.seed(serviceNames[i], file))
	}
	require.Equal(t, first, counts(), "seed kedua tidak menambah baris")
	assert.Equal(t, wantOwners, owners())
	var labelled int
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT count(*) FROM seed_space.spaces WHERE description ~ '^(Ini ruang contoh, bukan tempat sungguhan\. ){1}[^I]'`).Scan(&labelled))
	assert.Equal(t, 8, labelled, "keterangan contoh ditulis tepat sekali")
	for table, want := range map[string]int{"auth.kyc_verifications": 3, "space.spaces": 10, "space.rooms": 13, "space.space_reviews": 27, "space.home_banners": 3, "space.blog_posts": 2,
		"space.career_jobs": 2, "booking.vouchers": 5, "booking.voucher_activations": 4, "booking.bookings": 5, "booking.payout_requests": 1} {
		assert.Equal(t, want, first[table], table)
	}

	var orphans int
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT count(*) FROM seed_space.spaces s LEFT JOIN seed_auth.users u ON u.id = s.provider_id
		WHERE NOT COALESCE(u.is_spaceowner AND u.is_active AND u.registered_country = s.country, false)
		   OR NOT EXISTS (SELECT 1 FROM seed_space.rooms r WHERE r.space_id = s.id AND r.is_active)`).Scan(&orphans))
	assert.Zero(t, orphans, "semua space punya pemilik yang sah dan room aktif")
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT count(*) FROM seed_booking.bookings b
		LEFT JOIN seed_space.rooms r ON r.id = b.room_id AND r.space_id = b.space_id
		LEFT JOIN seed_space.spaces s ON s.id = b.space_id AND s.provider_id = b.owner_id
		LEFT JOIN seed_auth.users u ON u.id = b.renter_id
		WHERE r.id IS NULL OR s.id IS NULL OR u.id IS NULL OR b.invoice_number IS NULL OR b.checkin_token IS NULL`).Scan(&orphans))
	assert.Zero(t, orphans, "semua booking terhubung ke room, pemilik, dan penyewa")

	type money struct {
		Ref                                                               string
		Subtotal, Discount, Admin, Tax, Total, Commission, Net            int64
		Status                                                            string
		Days                                                              int
	}
	rows, err := conn.Query(t.Context(), `SELECT payment_ref_id, subtotal_amount, discount_amount, admin_fee_amount, tax_amount, total_paid_amount,
		commission_amount, owner_net_amount, status, (start_time AT TIME ZONE timezone)::date - (now() AT TIME ZONE timezone)::date
		FROM seed_booking.bookings ORDER BY payment_ref_id`)
	require.NoError(t, err)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[money])
	require.NoError(t, err)
	assert.Equal(t, []money{
		{"sim_booking_1", 500_000, 125_000, 5000, 41_250, 421_250, 125_000, 375_000, "CONFIRMED", 4},
		{"sim_booking_2", 900_000, 0, 5000, 99_000, 1_004_000, 225_000, 675_000, "CONFIRMED", 4},
		{"sim_booking_3", 400_000, 0, 5000, 44_000, 449_000, 100_000, 300_000, "CONFIRMED", 2},
		{"sim_booking_4", 960_000, 0, 5000, 105_600, 1_070_600, 240_000, 720_000, "COMPLETED", -5},
		{"sim_payout_source", 900_000, 0, 5000, 99_000, 1_004_000, 225_000, 675_000, "COMPLETED", -10},
	}, list)
	ids := map[string]string{}
	var ref, id string
	refs, err := conn.Query(t.Context(), `SELECT payment_ref_id, id::text FROM seed_booking.bookings`)
	require.NoError(t, err)
	_, err = pgx.ForEachRow(refs, []any{&ref, &id}, func() error { ids[ref] = id; return nil })
	require.NoError(t, err)

	raw, err := os.ReadFile("../../docs/seed/simulation.json")
	require.NoError(t, err)
	var file struct{ Password string }
	require.NoError(t, json.Unmarshal(raw, &file))
	as := func(name string) account { return login(t, "/auth/login", name+"@lockinspace.test", file.Password) }
	admin := login(t, "/auth/admin/login", "admin@lockinspace.test", file.Password)
	kemang, bandung, andi, sinta := as("owner.kemang"), as("owner.bandung"), as("customer1"), as("customer2")
	assert.Equal(t, kemang.User.ID, login(t, "/auth/login", "owner.kemang", file.Password).User.ID, "bisa login dengan username")

	rated := map[string]string{}
	for _, s := range get[[]struct {
		Slug   string
		Avg    float64 `json:"avg_rating"`
		Review int     `json:"review_count"`
	}](t, "/spaces?min_rating=3", "") {
		rated[s.Slug] = fmt.Sprintf("%.1f (%d)", s.Avg, s.Review)
	}
	assert.Equal(t, map[string]string{"kemang-creative-hub": "4.8 (4)", "dago-studio-collective": "4.0 (4)", "aula-layar": "3.0 (4)",
		"ruang-gema": "5.0 (3)", "panggung-merah": "4.3 (3)", "obrolan-malam": "3.5 (4)"}, rated)

	// Banner dan lowongan yang kedaluwarsa hanya terlihat admin.
	assert.Len(t, get[[]json.RawMessage](t, "/banners/active", ""), 2)
	assert.Len(t, get[bannerList](t, "/admin/banners", admin.Token).Banners, 3)
	assert.Len(t, get[[]json.RawMessage](t, "/careers", ""), 1)
	assert.Len(t, get[[]json.RawMessage](t, "/admin/careers", admin.Token), 2)
	assert.Len(t, get[[]post](t, "/blog/posts", ""), 2)

	// Payout yang menunggu sudah mengurangi saldo owner.
	payouts := get[ownerPayouts](t, "/owner/payouts", kemang.Token)
	assert.EqualValues(t, 175_000, payouts.Balances[0].Available)
	require.Len(t, payouts.Payouts, 1)

	// Batal H-2 kena denda 50%, lalu seed berikutnya tidak menghidupkannya lagi.
	assert.Equal(t, settlement{200_000, 244_000, 5000, 44_000}, *mine(t, andi, ids["sim_booking_3"]).Quote)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+ids["sim_booking_3"]+"/cancel", andi.Token, map[string]any{"refund_amount": 244_000})

	tk := get[checkinTicket](t, "/bookings/"+ids["sim_booking_1"]+"/checkin-qr", andi.Token)
	call(t, http.StatusNotFound, http.MethodPost, "/owner/checkin/verify", bandung.Token, map[string]string{"token": tk.Token})

	written := decode[review](t, call(t, http.StatusCreated, http.MethodPost, "/spaces/"+findBooking(t, sinta, ids["sim_booking_4"]).SpaceID+"/reviews", sinta.Token,
		map[string]any{"booking_id": ids["sim_booking_4"], "rating": 5, "comment": "Cahayanya bagus sampai siang."}))
	call(t, http.StatusOK, http.MethodPost, "/owner/reviews/"+written.ID+"/reply", bandung.Token, map[string]string{"reply": "Terima kasih, ditunggu lagi."})

	require.NoError(t, st.seed("booking-service", "simulation.json"))
	var status string
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT status FROM seed_booking.bookings WHERE id = $1`, ids["sim_booking_3"]).Scan(&status))
	assert.Equal(t, "CANCELLED", status)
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
