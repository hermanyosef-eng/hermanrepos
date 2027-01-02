// Package repository berisi akses data space_db.
package repository

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/space-service/internal/models"
)

var (
	ErrNotFound  = errors.New("data tidak ditemukan")
	ErrReference = errors.New("referensi tidak ditemukan")
	ErrDuplicate = errors.New("data sudah ada")
)

type Repo struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repo { return &Repo{pool} }

func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return ErrReference
		case "23505":
			return ErrDuplicate
		}
	}
	return err
}

// rating dibulatkan seperti yang dilihat pengunjung, supaya filter dan urutannya cocok dengan angka di kartu.
const rating = `round(s.avg_rating, 1)`

// serving: disetujui admin dan pemiliknya tidak nonaktif, jadi booking yang sudah ada tetap dilayani walau space-nya dijeda.
const serving = `(s.is_active AND NOT EXISTS (SELECT 1 FROM inactive_users u WHERE u.user_id = s.provider_id))`

// available: menerima booking baru.
const available = `(s.paused_at IS NULL AND ` + serving + `)`

const selectSpace = `
	SELECT s.id::text, s.provider_id::text, s.category_id::text, c.name, c.slug, s.title, s.slug, s.description,
	       s.area_sqm::float8, s.max_capacity, s.price_per_hour, s.min_duration_hours, s.duration_step_hours, s.buffer_minutes,
	       s.location_city, s.address, s.is_active, s.created_at,
	       COALESCE((SELECT json_agg(json_build_object('media_type', m.media_type, 'url', m.url, 'sort_order', m.sort_order)
	                 ORDER BY m.sort_order) FROM space_media m WHERE m.space_id = s.id), '[]'),
	       s.timezone,
	       COALESCE((SELECT json_agg(json_build_object('day_of_week', h.day_of_week, 'open_time', left(h.open_time::text, 5),
	                 'close_time', left(h.close_time::text, 5)) ORDER BY h.day_of_week)
	                 FROM space_operating_hours h WHERE h.space_id = s.id), '[]'),
	       ` + available + `, s.latitude, s.longitude, s.google_maps_url, s.approved_at,
	       COALESCE(s.country, 'ID'), COALESCE(s.province_state, ''), COALESCE(s.regency_district, ''), COALESCE(s.subdistrict, ''),
	       COALESCE(s.postal_code, ''), COALESCE(s.po_box, ''),
	       s.reschedule_deadline_days, s.cancel_free_days_before, s.late_cancel_penalty_percent::float8,
	       COALESCE((SELECT json_agg(json_build_object('id', r.id, 'space_id', r.space_id, 'name', r.name, 'category', r.category,
	                 'category_name', rc.name, 'category_icon', COALESCE(rc.icon, ''),
	                 'description', COALESCE(r.description, ''), 'area_sqm', r.area_sqm, 'capacity', r.capacity,
	                 'price_per_hour', r.price_per_hour, 'min_duration_hours', r.min_duration_hours,
	                 'duration_step_hours', r.duration_step_hours, 'buffer_minutes', r.buffer_minutes, 'is_active', r.is_active, 'price_rules', r.price_rules, 'last_minute_percent', r.last_minute_percent,
	                 'created_at', r.created_at, 'updated_at', r.updated_at,
	                 'status', r.op_status, 'status_note', r.op_note, 'closed_from', COALESCE(to_char(r.op_from, 'YYYY-MM-DD'), ''),
	                 'closed_until', COALESCE(to_char(r.op_until, 'YYYY-MM-DD'), '')) ORDER BY r.created_at, r.id)
	                 FROM rooms r JOIN space_categories rc ON rc.slug = r.category WHERE r.space_id = s.id AND r.is_active), '[]'),
	       ` + rating + `::float8, s.review_count, COALESCE(s.host_display_name, ''), COALESCE(s.contact_phone, ''),
	       s.paused_at IS NOT NULL, COALESCE(s.takedown_reason, ''), ` + serving + `,
	       ARRAY(SELECT DISTINCT a.category::text FROM space_addons sa JOIN addons a ON a.id = sa.addon_id WHERE sa.space_id = s.id AND a.is_active ORDER BY 1)
	FROM spaces s JOIN space_categories c ON c.id = s.category_id `

func scanSpace(row pgx.CollectableRow) (s models.Space, err error) {
	err = row.Scan(&s.ID, &s.ProviderID, &s.CategoryID, &s.CategoryName, &s.CategorySlug, &s.Title, &s.Slug,
		&s.Description, &s.AreaSqm, &s.MaxCapacity, &s.PricePerHour, &s.MinDurationHours, &s.DurationStepHours, &s.BufferMinutes,
		&s.LocationCity, &s.Address, &s.IsActive, &s.CreatedAt, &s.Media, &s.Timezone, &s.OperatingHours, &s.IsAvailable,
		&s.Latitude, &s.Longitude, &s.GoogleMapsURL, &s.ApprovedAt,
		&s.Country, &s.ProvinceState, &s.RegencyDistrict, &s.Subdistrict, &s.PostalCode, &s.POBox,
		&s.RescheduleDeadlineDays, &s.CancelFreeDaysBefore, &s.LateCancelPenaltyPercent, &s.Rooms, &s.AvgRating, &s.ReviewCount, &s.HostDisplayName, &s.ContactPhone,
		&s.IsPaused, &s.TakedownReason, &s.IsServing, &s.AddonKinds)
	s.Currency = models.Currency(s.Country)
	return s, err
}

func (r *Repo) spaces(ctx context.Context, tail string, args ...any) ([]models.Space, error) {
	rows, err := r.pool.Query(ctx, selectSpace+tail, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanSpace)
}

func (r *Repo) one(ctx context.Context, tail string, args ...any) (models.Space, error) {
	list, err := r.spaces(ctx, tail, args...)
	if err != nil {
		return models.Space{}, err
	}
	if len(list) == 0 {
		return models.Space{}, ErrNotFound
	}
	return list[0], nil
}

// Filter: nilai nol berarti tidak difilter, kecuali Country yang wajib. Country kosong tidak cocok dengan space mana pun.
type Filter struct {
	Query, Category, City string
	Country               string
	MinPrice, MaxPrice    int
	// MinDuration: lama sewa paling sedikit yang diinginkan customer. Space dengan sewa minimum di atasnya tidak ikut.
	MinDuration int
	MinCapacity int
	// MinRating: space yang belum diulas bernilai 0, jadi tidak ikut kalau filter ini dipakai.
	MinRating float64
	// Hours: space harus bisa dibooking tepat selama ini, termasuk kelipatan durasinya.
	Hours         int
	Sort          string
	Limit, Offset int
}

const SortNewest = "newest"

// orderBy ditempel langsung ke SQL, jadi isinya hanya boleh dari sini. s.id membuat urutan tetap sama antar halaman.
var orderBy = map[string]string{
	// Kata kunci yang cocok di nama space tampil lebih dulu.
	SortNewest:      `($1 <> '' AND strpos(lower(s.title), lower($1)) > 0) DESC, s.created_at DESC, s.id`,
	"price_asc":     `s.price_per_hour ASC, s.created_at DESC, s.id`,
	"price_desc":    `s.price_per_hour DESC, s.created_at DESC, s.id`,
	"capacity_asc":  `s.max_capacity ASC, s.created_at DESC, s.id`,
	"capacity_desc": `s.max_capacity DESC, s.created_at DESC, s.id`,
	"rating_desc":   rating + ` DESC, s.review_count DESC, s.created_at DESC, s.id`,
}

func ValidSort(sort string) bool {
	_, ok := orderBy[sort]
	return ok
}

func Sorts() []string { return slices.Sorted(maps.Keys(orderBy)) }

// Cities mengembalikan kota di satu negara yang punya space tayang. Beda huruf besar-kecil dianggap kota yang sama.
func (r *Repo) Cities(ctx context.Context, country string) ([]models.City, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT min(s.location_city COLLATE "C"), s.country FROM spaces s WHERE `+available+` AND s.country = $1
		GROUP BY lower(s.location_city), s.country ORDER BY lower(s.location_city)`, country)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.City])
}

// matches adalah syarat pencarian. Parameternya diisi Filter.args.
const matches = `
		WHERE `+available+`
		  AND ($1 = '' OR strpos(lower(concat_ws(' ', s.title, s.description, s.location_city, s.address,
		                                              s.province_state, s.regency_district, s.subdistrict, c.name)), lower($1)) > 0)
		  -- Satu room yang sama harus memenuhi semua syaratnya.
		  AND EXISTS (SELECT 1 FROM rooms r WHERE r.space_id = s.id AND r.is_active
		    AND ($2 = '' OR c.slug = $2 OR r.category = $2)
		    AND r.capacity >= $3
		    AND ($4 = 0 OR ($4 >= r.min_duration_hours AND ($4 - r.min_duration_hours) % r.duration_step_hours = 0))
		    AND r.price_per_hour >= $6
		    AND ($7::bigint = 0 OR r.price_per_hour <= $7)
		    AND ($8 = 0 OR r.min_duration_hours <= $8))
		  AND ($5 = '' OR lower(s.location_city) = lower($5))
		  AND s.country = $9
		  AND `+rating+` >= $10::float8::numeric`

func (f Filter) args() []any {
	return []any{f.Query, f.Category, f.MinCapacity, f.Hours, f.City, f.MinPrice, f.MaxPrice, f.MinDuration, f.Country, f.MinRating}
}

func (r *Repo) Search(ctx context.Context, f Filter) ([]models.Space, error) {
	return r.spaces(ctx, matches+`
		ORDER BY `+cmp.Or(orderBy[f.Sort], orderBy[SortNewest])+` LIMIT $11 OFFSET $12`, append(f.args(), f.Limit, f.Offset)...)
}

// Count menghitung semua hasil Search tanpa Limit dan Offset.
func (r *Repo) Count(ctx context.Context, f Filter) (n int, err error) {
	err = r.pool.QueryRow(ctx, `SELECT count(*) FROM spaces s JOIN space_categories c ON c.id = s.category_id `+matches, f.args()...).Scan(&n)
	return n, err
}

// ActiveBySlug juga mengembalikan space milik akun nonaktif (is_available false), supaya customer yang
// sudah booking tetap bisa membuka detailnya. Space yang belum atau tidak lagi disetujui admin, dan yang ada di negara lain, tidak ditemukan.
func (r *Repo) ActiveBySlug(ctx context.Context, slug, country string) (models.Space, error) {
	return r.one(ctx, `WHERE s.slug = $1 AND s.is_active AND s.country = $2`, slug, country)
}

func (r *Repo) ActiveByID(ctx context.Context, id string) (models.Space, error) {
	return r.one(ctx, `WHERE s.id = $1 AND s.is_active`, id)
}

func (r *Repo) ByProvider(ctx context.Context, providerID string) ([]models.Space, error) {
	limit, offset := 100, 0
	if p := models.PagerFrom(ctx); p != nil {
		if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM spaces WHERE provider_id = $1`, providerID).Scan(&p.Total); err != nil {
			return nil, err
		}
		limit, offset = models.PageSize, p.Offset()
	}
	return r.spaces(ctx, `WHERE s.provider_id = $1 ORDER BY s.created_at DESC, s.id LIMIT $2 OFFSET $3`, providerID, limit, offset)
}

// adminStatus adalah syarat setiap pilihan status di /admin/spaces. Nilainya konstanta, jadi aman disambung ke query.
var adminStatus = map[string]string{
	"":        `true`,
	"pending": `(NOT s.is_active AND s.approved_at IS NULL)`,
	"live":    available,
	"paused":  `(s.is_active AND s.paused_at IS NOT NULL)`,
	"hidden":  `(s.is_active AND s.paused_at IS NULL AND NOT ` + available + `)`,
	"down":    `(NOT s.is_active AND s.approved_at IS NOT NULL)`,
}

func IsAdminStatus(s string) bool { _, ok := adminStatus[s]; return ok }

// AllForAdmin mengembalikan satu halaman beserta jumlah semua hasilnya. Yang belum tayang ada di atas.
func (r *Repo) AllForAdmin(ctx context.Context, query, status string, limit, offset int) (list []models.Space, total int, err error) {
	where := `WHERE ` + adminStatus[status] + ` AND ($1 = '' OR strpos(lower(concat_ws(' ', s.title, s.location_city, s.address, s.host_display_name)), lower($1)) > 0)`
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM spaces s `+where, query).Scan(&total); err != nil {
		return nil, 0, err
	}
	list, err = r.spaces(ctx, where+` ORDER BY s.is_active, s.created_at DESC, s.id LIMIT $2 OFFSET $3`, query, limit, offset)
	return list, total, err
}

// CreateSpace menyimpan space, seluruh medianya, dan room-nya dalam satu transaksi.
func (r *Repo) CreateSpace(ctx context.Context, providerID, slug string, active bool, in models.SpaceInput) (models.Space, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO spaces (provider_id, category_id, title, slug, description, area_sqm, max_capacity, price_per_hour,
			                    min_duration_hours, duration_step_hours, location_city, address, is_active, timezone, buffer_minutes,
			                    latitude, longitude, google_maps_url, country, province_state, regency_district, subdistrict,
			                    postal_code, po_box, approved_at, reschedule_deadline_days, cancel_free_days_before, late_cancel_penalty_percent, host_display_name, contact_phone)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, NULLIF($20, ''),
			        NULLIF($21, ''), NULLIF($22, ''), NULLIF($23, ''), NULLIF($24, ''), CASE WHEN $13 THEN now() END, $25, $26, $27::float8, NULLIF($28, ''), NULLIF($29, '')) RETURNING id::text`,
			providerID, in.CategoryID, in.Title, slug, in.Description, in.AreaSqm, in.MaxCapacity, in.PricePerHour,
			in.MinDurationHours, in.DurationStepHours, in.LocationCity, in.Address, active, in.Timezone, in.BufferMinutes,
			in.Latitude, in.Longitude, in.GoogleMapsURL, in.Country, in.ProvinceState, in.RegencyDistrict, in.Subdistrict,
			in.PostalCode, in.POBox, in.RescheduleDeadlineDays, in.CancelFreeDaysBefore, in.LateCancelPenaltyPercent, in.HostDisplayName, in.ContactPhone).Scan(&id); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		queueRooms(batch, id, in)
		queueMedia(batch, id, in.Media)
		queueHours(batch, id, in.OperatingHours)
		return tx.SendBatch(ctx, batch).Close()
	})
	if err != nil {
		return models.Space{}, translate(err)
	}
	return r.one(ctx, `WHERE s.id = $1`, id)
}

// UpdateSpace mengganti seluruh isi space milik providerID. Slug dan status persetujuannya tetap,
// jadi tautan yang sudah dibagikan masih bisa dibuka. Kalau room aktifnya hanya satu, room itu mengikuti isian space;
// kalau lebih, harga dan kapasitas space dihitung lagi dari room-nya.
func (r *Repo) UpdateSpace(ctx context.Context, id, providerID string, in models.SpaceInput) (models.Space, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE spaces SET category_id = $3, title = $4, description = $5, area_sqm = $6, max_capacity = $7, price_per_hour = $8,
			                  min_duration_hours = $9, duration_step_hours = $10, location_city = $11, address = $12, timezone = $13,
			                  buffer_minutes = $14, latitude = $15, longitude = $16, google_maps_url = $17, country = $18,
			                  province_state = NULLIF($19, ''), regency_district = NULLIF($20, ''), subdistrict = NULLIF($21, ''),
			                  postal_code = NULLIF($22, ''), po_box = NULLIF($23, ''), reschedule_deadline_days = $24,
			                  cancel_free_days_before = $25, late_cancel_penalty_percent = $26::float8, host_display_name = NULLIF($27, ''),
			                  contact_phone = NULLIF($28, '')
			WHERE id = $1 AND provider_id = $2`,
			id, providerID, in.CategoryID, in.Title, in.Description, in.AreaSqm, in.MaxCapacity, in.PricePerHour,
			in.MinDurationHours, in.DurationStepHours, in.LocationCity, in.Address, in.Timezone, in.BufferMinutes,
			in.Latitude, in.Longitude, in.GoogleMapsURL, in.Country, in.ProvinceState, in.RegencyDistrict, in.Subdistrict,
			in.PostalCode, in.POBox, in.RescheduleDeadlineDays, in.CancelFreeDaysBefore, in.LateCancelPenaltyPercent, in.HostDisplayName, in.ContactPhone)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		batch := &pgx.Batch{}
		batch.Queue(`UPDATE rooms r SET category = c.slug, area_sqm = s.area_sqm, capacity = s.max_capacity, price_per_hour = s.price_per_hour,
			min_duration_hours = s.min_duration_hours, duration_step_hours = s.duration_step_hours, buffer_minutes = s.buffer_minutes, updated_at = now()
			FROM spaces s JOIN space_categories c ON c.id = s.category_id
			WHERE r.space_id = $1 AND r.is_active AND s.id = $1 AND (SELECT count(*) FROM rooms WHERE space_id = $1 AND is_active) = 1`, id)
		batch.Queue(syncSpace, id)
		batch.Queue(`DELETE FROM space_media WHERE space_id = $1`, id)
		batch.Queue(`DELETE FROM space_operating_hours WHERE space_id = $1`, id)
		queueMedia(batch, id, in.Media)
		queueHours(batch, id, in.OperatingHours)
		return tx.SendBatch(ctx, batch).Close()
	})
	if err != nil {
		return models.Space{}, translate(err)
	}
	return r.one(ctx, `WHERE s.id = $1`, id)
}

func queueMedia(batch *pgx.Batch, spaceID string, media []models.Media) {
	for i, m := range media {
		batch.Queue(`INSERT INTO space_media (space_id, media_type, url, sort_order) VALUES ($1, $2, $3, $4)`,
			spaceID, m.MediaType, m.URL, i)
	}
}

// ReplaceMedia mengganti seluruh foto dan video. providerID kosong berarti admin, yang boleh mengubah space siapa pun.
func (r *Repo) ReplaceMedia(ctx context.Context, spaceID, providerID string, media []models.Media) error {
	return translate(pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `SELECT 1 FROM spaces WHERE id = $1 AND ($2 = '' OR provider_id = NULLIF($2, '')::uuid) FOR UPDATE`,
			spaceID, providerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		batch := &pgx.Batch{}
		batch.Queue(`DELETE FROM space_media WHERE space_id = $1`, spaceID)
		queueMedia(batch, spaceID, media)
		return tx.SendBatch(ctx, batch).Close()
	}))
}

func queueHours(batch *pgx.Batch, spaceID string, hours []models.OperatingHours) {
	for _, h := range hours {
		batch.Queue(`INSERT INTO space_operating_hours (space_id, day_of_week, open_time, close_time)
			VALUES ($1, $2, $3::text::time, $4::text::time)`, spaceID, h.DayOfWeek, h.OpenTime, h.CloseTime)
	}
}

// ReplaceHours mengganti seluruh jadwal mingguan sekaligus.
func (r *Repo) ReplaceHours(ctx context.Context, spaceID, timezone string, hours []models.OperatingHours) error {
	return translate(pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		batch.Queue(`UPDATE spaces SET timezone = $2 WHERE id = $1`, spaceID, timezone)
		batch.Queue(`DELETE FROM space_operating_hours WHERE space_id = $1`, spaceID)
		queueHours(batch, spaceID, hours)
		return tx.SendBatch(ctx, batch).Close()
	}))
}

// BackfillHours memberi jadwal 24 jam pada space yang dibuat sebelum fitur jam operasional ada.
func (r *Repo) BackfillHours(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO space_operating_hours (space_id, day_of_week, open_time, close_time)
		SELECT s.id, d, '00:00', '24:00' FROM spaces s CROSS JOIN generate_series(0, 6) AS d
		WHERE NOT EXISTS (SELECT 1 FROM space_operating_hours h WHERE h.space_id = s.id)
		ON CONFLICT DO NOTHING`)
	return err
}

// OwnedBy: providerID kosong berarti admin, yang boleh membuka space siapa pun.
func (r *Repo) OwnedBy(ctx context.Context, id, providerID string) (models.Space, error) {
	return r.one(ctx, `WHERE s.id = $1 AND ($2 = '' OR s.provider_id = NULLIF($2, '')::uuid)`, id, providerID)
}

func (r *Repo) BySlug(ctx context.Context, slug string) (models.Space, error) {
	return r.one(ctx, `WHERE s.slug = $1`, slug)
}

// SetActive menyetujui atau menurunkan space, dan mencatat admin serta alasannya di space_moderations. Alasan di space-nya sendiri
// hanya tersimpan selama space itu diturunkan.
func (r *Repo) SetActive(ctx context.Context, id, adminID string, active bool, reason string) (ownerID, title string, err error) {
	err = r.pool.QueryRow(ctx, `
		WITH changed AS (
			UPDATE spaces SET is_active = $2, takedown_reason = CASE WHEN $2 THEN NULL ELSE $3::text END,
				approved_at = COALESCE(approved_at, CASE WHEN $2 THEN now() END) WHERE id = $1 RETURNING id, provider_id, title
		), logged AS (
			INSERT INTO space_moderations (space_id, admin_id, is_active, reason) SELECT id, $4::uuid, $2, CASE WHEN $2 THEN '' ELSE $3::text END FROM changed
		)
		SELECT provider_id::text, title FROM changed`, id, active, reason, adminID).Scan(&ownerID, &title)
	return ownerID, title, translate(err)
}

// FirstApproval mengembalikan pemilik space yang belum pernah disetujui. Kosong berarti sudah pernah, atau space-nya tidak ada.
func (r *Repo) FirstApproval(ctx context.Context, id string) (ownerID string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT provider_id::text FROM spaces WHERE id = $1 AND approved_at IS NULL`, id).Scan(&ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return ownerID, translate(err)
}

// SetPaused dipakai pemilik space untuk berhenti menerima booking baru sementara waktu. Booking yang sudah ada tetap berjalan.
func (r *Repo) SetPaused(ctx context.Context, id, providerID string, paused bool) error {
	return r.exec(ctx, `UPDATE spaces SET paused_at = CASE WHEN $3 THEN COALESCE(paused_at, now()) END WHERE id = $1 AND provider_id = $2`, id, providerID, paused)
}

// SetLocation mengganti lokasi peta. providerID kosong berarti admin, yang boleh mengubah space siapa pun.
func (r *Repo) SetLocation(ctx context.Context, id, providerID string, l models.Location) error {
	return r.exec(ctx, `UPDATE spaces SET latitude = $3, longitude = $4, google_maps_url = $5
		WHERE id = $1 AND ($2 = '' OR provider_id = NULLIF($2, '')::uuid)`, id, providerID, l.Latitude, l.Longitude, l.GoogleMapsURL)
}

func (r *Repo) exec(ctx context.Context, sql string, args ...any) error {
	tag, err := r.pool.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return translate(err)
}
