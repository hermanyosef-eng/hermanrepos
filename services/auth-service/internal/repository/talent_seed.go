package repository

import (
	"context"
	"strings"
)

// Contoh direktori talent untuk development. Setiap langkah aman diulang: yang sudah ada tidak disentuh, jadi
// database yang sudah berisi contoh lama ikut dilengkapi. Akun contoh tanpa password, jadi tidak bisa dipakai login;
// akun customer default ($1) ikut dijadikan talent supaya dashboard-nya bisa dicoba.
var talentSeed = []string{
	`WITH demo (email, name, slug, headline, bio, category, city, photo, verified) AS (VALUES
	  ('talent.sari@lockinspace.test', 'Sari Lensa', 'sari-lensa', 'Fotografer panggung dan produk', 'Delapan tahun memotret konser, peluncuran produk, dan katalog. File hasil edit dikirim dalam tiga hari.', 'photographer', 'Jakarta', '1511379938547-c1f69419868d', true),
	  ('talent.bimo@lockinspace.test', 'Bimo Sound', 'bimo-sound', 'Sound engineer untuk live set', 'Mixing panggung kecil sampai menengah. Membawa mixer dan mikrofon cadangan.', 'sound-engineer', 'Bandung', '1598488035139-bdbb2231ce04', false),
	  ('talent.nadia@lockinspace.test', 'MC Nadia', 'mc-nadia', 'MC dan moderator dwibahasa', 'Memandu seminar, peluncuran, dan gathering dalam bahasa Indonesia dan Inggris.', 'mc-moderator', 'Jakarta', '1503095396549-807759245b35', true),
	  ('talent.panggung@lockinspace.test', 'Panggung Kita EO', 'panggung-kita', 'Event organizer komunitas', 'Tim kecil untuk gathering, pameran, dan showcase komunitas: konsep, vendor, dan rundown.', 'event-organizer', 'Surabaya', '1470225620780-dba8ba36b745', false)
	), account AS (
	  INSERT INTO users (full_name, email, password_hash, role, is_verified, email_verified_at, profile_completed, is_talent)
	  SELECT name, email, '', 'customer', true, now(), true, true FROM demo
	  ON CONFLICT (email) DO NOTHING RETURNING id, email
	)
	INSERT INTO talent_profiles (user_id, slug, name, headline, bio, photo_url, categories, cities, status, verified_until)
	SELECT a.id, d.slug, d.name, d.headline, d.bio, 'https://images.unsplash.com/photo-' || d.photo || '?w=600&q=75&auto=format&fit=crop',
	  ARRAY[d.category], ARRAY[d.city], 'PUBLISHED', CASE WHEN d.verified THEN now() + interval '1 year' END
	FROM demo d JOIN account a USING (email)`,

	`WITH owner AS (
	  UPDATE users SET is_talent = true WHERE username = $1 AND role = 'customer' AND deleted_at IS NULL
	    AND NOT EXISTS (SELECT 1 FROM talent_profiles p WHERE p.user_id = users.id)
	  RETURNING id
	)
	INSERT INTO talent_profiles (user_id, slug, name, headline, bio, photo_url, categories, cities, status)
	SELECT id, 'dina-visual', 'Dina Visual', 'Videografer dan model foto', 'Video pendek untuk acara dan media sosial, juga model untuk katalog.',
	  'https://images.unsplash.com/photo-1508700929628-666bc8bd84ea?w=600&q=75&auto=format&fit=crop', ARRAY['videographer', 'photo-model'], ARRAY['Jakarta', 'Bandung'], 'PUBLISHED'
	FROM owner ON CONFLICT (slug) DO NOTHING`,

	`INSERT INTO talent_packages (profile_id, title, description, price, currency, duration_hours)
	SELECT p.id, d.title, d.description, d.price, 'IDR', d.hours FROM (VALUES
	  ('sari-lensa', 'Dokumentasi acara', '1 fotografer, 150 foto diedit', 1500000, 4),
	  ('sari-lensa', 'Foto produk', 'Sampai 20 produk dengan latar polos', 900000, 3),
	  ('bimo-sound', 'Live mixing', 'Termasuk cek suara', 1200000, 5),
	  ('bimo-sound', 'Rekam latihan', 'Multitrack dan mixdown kasar', 750000, 3),
	  ('mc-nadia', 'Memandu acara', 'Termasuk satu kali briefing', 900000, 3),
	  ('mc-nadia', 'Moderator diskusi', 'Persiapan pertanyaan bersama panitia', 1100000, 3),
	  ('panggung-kita', 'Paket mini gathering', 'Sampai 50 orang', 5000000, 8),
	  ('dina-visual', 'Video pendek', '1 video 60 detik siap unggah', 1000000, 3),
	  ('dina-visual', 'Model katalog', 'Maksimal 4 ganti busana', 800000, 4)
	) AS d (slug, title, description, price, hours)
	JOIN talent_profiles p ON p.slug = d.slug JOIN users u ON u.id = p.user_id AND (u.password_hash = '' OR u.username = $1)
	WHERE NOT EXISTS (SELECT 1 FROM talent_packages x WHERE x.profile_id = p.id AND x.title = d.title)
	  AND (SELECT count(*) FROM talent_packages x WHERE x.profile_id = p.id AND x.is_active) < 2`,

	`INSERT INTO talent_portfolio (profile_id, media_url, media_type, caption)
	SELECT p.id, CASE WHEN d.kind = 'IMAGE' THEN 'https://images.unsplash.com/photo-' || d.media || '?w=800&q=75&auto=format&fit=crop' ELSE d.media END, d.kind, d.caption
	FROM (VALUES
	  ('sari-lensa', 'IMAGE', '1470225620780-dba8ba36b745', 'Konser komunitas'), ('sari-lensa', 'IMAGE', '1519892300165-cb5542fb47c7', 'Detail alat musik'),
	  ('sari-lensa', 'IMAGE', '1520523839897-bd0b52f945a0', 'Sesi piano'), ('sari-lensa', 'LINK', 'https://youtu.be/aqz-KE-bpKQ', 'Cuplikan dokumentasi'),
	  ('bimo-sound', 'IMAGE', '1598488035139-bdbb2231ce04', 'Ruang mixing'), ('bimo-sound', 'IMAGE', '1511379938547-c1f69419868d', 'Persiapan panggung'),
	  ('bimo-sound', 'LINK', 'https://youtu.be/aqz-KE-bpKQ', 'Contoh live set'),
	  ('mc-nadia', 'IMAGE', '1507676184212-d03ab07a01bf', 'Memandu seminar'), ('mc-nadia', 'IMAGE', '1503095396549-807759245b35', 'Malam penghargaan'),
	  ('panggung-kita', 'IMAGE', '1508700929628-666bc8bd84ea', 'Showcase komunitas'), ('panggung-kita', 'IMAGE', '1470225620780-dba8ba36b745', 'Mini festival'),
	  ('dina-visual', 'IMAGE', '1508700929628-666bc8bd84ea', 'Video acara'), ('dina-visual', 'IMAGE', '1520523839897-bd0b52f945a0', 'Foto katalog'),
	  ('dina-visual', 'LINK', 'https://youtu.be/aqz-KE-bpKQ', 'Showreel')
	) AS d (slug, kind, media, caption)
	JOIN talent_profiles p ON p.slug = d.slug JOIN users u ON u.id = p.user_id AND (u.password_hash = '' OR u.username = $1)
	WHERE NOT EXISTS (SELECT 1 FROM talent_portfolio x WHERE x.profile_id = p.id)`,

	`INSERT INTO users (full_name, email, password_hash, role, is_verified, email_verified_at, profile_completed)
	SELECT name, email, '', 'customer', true, now(), true FROM (VALUES
	  ('Rina Wulandari', 'pelanggan.rina@lockinspace.test'), ('Dimas Prakoso', 'pelanggan.dimas@lockinspace.test'), ('Ayu Lestari', 'pelanggan.ayu@lockinspace.test')
	) AS d (name, email) ON CONFLICT (email) DO NOTHING`,

	// Job yang sudah selesai beserta ulasannya.
	`WITH demo (slug, email, rating, comment) AS (VALUES
	  ('sari-lensa', 'pelanggan.rina@lockinspace.test', 5, 'Datang lebih awal dan hasil fotonya tajam.'),
	  ('sari-lensa', 'pelanggan.dimas@lockinspace.test', 5, 'Arahannya jelas, semua momen penting dapat.'),
	  ('sari-lensa', 'pelanggan.ayu@lockinspace.test', 4, 'Bagus, pengiriman file mundur sehari.'),
	  ('mc-nadia', 'pelanggan.rina@lockinspace.test', 4, 'Acara berjalan tepat waktu.'),
	  ('mc-nadia', 'pelanggan.ayu@lockinspace.test', 3, 'Cukup baik.'),
	  ('bimo-sound', 'pelanggan.dimas@lockinspace.test', 5, 'Suaranya bersih sepanjang set.'),
	  ('bimo-sound', 'pelanggan.ayu@lockinspace.test', 2, 'Sempat ada dengung di awal.'),
	  ('dina-visual', 'pelanggan.rina@lockinspace.test', 4, 'Videonya rapi dan cepat jadi.')
	), pick AS (
	  SELECT p.id AS profile_id, c.id AS customer_id, k.id AS package_id, k.title, k.price, k.currency, k.duration_hours, d.rating, d.comment
	  FROM demo d JOIN talent_profiles p ON p.slug = d.slug JOIN users u ON u.id = p.user_id AND (u.password_hash = '' OR u.username = $1)
	  JOIN users c ON c.email = d.email
	  JOIN LATERAL (SELECT * FROM talent_packages WHERE profile_id = p.id AND is_active ORDER BY created_at, id LIMIT 1) k ON true
	  WHERE NOT EXISTS (SELECT 1 FROM talent_reviews r WHERE r.profile_id = p.id AND r.customer_id = c.id)
	), job AS (
	  INSERT INTO talent_jobs (profile_id, package_id, customer_id, title, price, currency, duration_hours, job_date, status)
	  SELECT profile_id, package_id, customer_id, title, price, currency, duration_hours, current_date - 14, 'COMPLETED' FROM pick
	  RETURNING id, profile_id, customer_id
	)
	INSERT INTO talent_reviews (profile_id, customer_id, job_id, rating, comment)
	SELECT j.profile_id, j.customer_id, j.id, p.rating, p.comment FROM job j JOIN pick p USING (profile_id, customer_id)`,

	// Contoh badge Certified, tanpa file.
	`INSERT INTO talent_certificates (profile_id, title, issuer, file_name, status)
	SELECT p.id, 'Sertifikasi Fotografi (contoh)', 'Lembaga Contoh', '', 'APPROVED' FROM talent_profiles p JOIN users u ON u.id = p.user_id
	WHERE u.email = 'talent.sari@lockinspace.test' AND NOT EXISTS (SELECT 1 FROM talent_certificates c WHERE c.profile_id = p.id)`,
}

// SeedDemo hanya dipanggil di luar production. username adalah akun customer default, boleh kosong.
func (r *Talent) SeedDemo(ctx context.Context, username string) error {
	for _, sql := range talentSeed {
		var args []any
		if strings.Contains(sql, "$1") {
			args = append(args, username)
		}
		if _, err := r.pool.Exec(ctx, sql, args...); err != nil {
			return err
		}
	}
	return nil
}
