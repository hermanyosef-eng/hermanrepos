package repository

import "context"

// seedTalents: contoh direktori talent untuk development. Akunnya tanpa password, jadi tidak bisa dipakai login.
// Aman diulang: akun dan profil yang sudah ada tidak disentuh.
const seedTalents = `
WITH demo (email, name, slug, headline, category, city, photo, title, price, hours, verified) AS (VALUES
  ('talent.sari@lockinspace.test', 'Sari Lensa', 'sari-lensa', 'Fotografer panggung dan produk', 'photographer', 'Jakarta', '1511379938547-c1f69419868d', 'Dokumentasi acara', 1500000, 4, true),
  ('talent.bimo@lockinspace.test', 'Bimo Sound', 'bimo-sound', 'Sound engineer untuk live set', 'sound-engineer', 'Bandung', '1598488035139-bdbb2231ce04', 'Live mixing', 1200000, 5, false),
  ('talent.nadia@lockinspace.test', 'MC Nadia', 'mc-nadia', 'MC dan moderator dwibahasa', 'mc-moderator', 'Jakarta', '1503095396549-807759245b35', 'Memandu acara', 900000, 3, true),
  ('talent.panggung@lockinspace.test', 'Panggung Kita EO', 'panggung-kita', 'Event organizer komunitas', 'event-organizer', 'Surabaya', '1470225620780-dba8ba36b745', 'Paket mini gathering', 5000000, 8, false)
), account AS (
  INSERT INTO users (full_name, email, password_hash, role, is_verified, email_verified_at, profile_completed, is_talent)
  SELECT name, email, '', 'customer', true, now(), true, true FROM demo
  ON CONFLICT (email) DO NOTHING RETURNING id, email
), profile AS (
  INSERT INTO talent_profiles (user_id, slug, name, headline, bio, photo_url, categories, cities, status, verified_until)
  SELECT a.id, d.slug, d.name, d.headline, 'Data contoh untuk development.', 'https://images.unsplash.com/photo-' || d.photo || '?w=600&q=75&auto=format&fit=crop',
    ARRAY[d.category], ARRAY[d.city], 'PUBLISHED', CASE WHEN d.verified THEN now() + interval '1 year' END
  FROM demo d JOIN account a USING (email) RETURNING id, slug
)
INSERT INTO talent_packages (profile_id, title, price, currency, duration_hours)
SELECT p.id, d.title, d.price, 'IDR', d.hours FROM demo d JOIN profile p USING (slug)`

// SeedDemo hanya dipanggil di luar production.
func (r *Talent) SeedDemo(ctx context.Context) error {
	if _, err := r.pool.Exec(ctx, seedTalents); err != nil {
		return err
	}
	// Contoh badge Certified, tanpa file.
	_, err := r.pool.Exec(ctx, `INSERT INTO talent_certificates (profile_id, title, issuer, file_name, status)
		SELECT p.id, 'Sertifikasi Fotografi (contoh)', 'Lembaga Contoh', '', 'APPROVED' FROM talent_profiles p JOIN users u ON u.id = p.user_id
		WHERE u.email = 'talent.sari@lockinspace.test' AND NOT EXISTS (SELECT 1 FROM talent_certificates c WHERE c.profile_id = p.id)`)
	return err
}
