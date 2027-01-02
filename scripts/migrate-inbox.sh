#!/bin/sh
# Menyalin notifikasi, chat, dan tiket bantuan dari auth_db ke inbox_db. Dijalankan di container postgres
# sesudah inbox-service menyala (tabelnya sudah dibuat):
#   docker compose exec -T postgres sh < scripts/migrate-inbox.sh
# Aman diulang: baris yang sudah ada dilewati. Tabel di auth_db tidak diubah.
set -eu

copy() {
	table=$1
	cols=$2
	psql -U "$POSTGRES_USER" -d auth_db -v ON_ERROR_STOP=1 -qc "COPY (SELECT $cols FROM $table) TO STDOUT" |
		psql -U "$POSTGRES_USER" -d inbox_db -v ON_ERROR_STOP=1 -q1 \
			-c "CREATE TEMP TABLE incoming (LIKE $table INCLUDING DEFAULTS) ON COMMIT DROP" \
			-c "\\copy incoming ($cols) FROM pstdin" \
			-c "INSERT INTO $table ($cols) SELECT $cols FROM incoming ON CONFLICT DO NOTHING"
	echo "$table: $(psql -U "$POSTGRES_USER" -d auth_db -Atc "SELECT count(*) FROM $table") di auth_db, $(psql -U "$POSTGRES_USER" -d inbox_db -Atc "SELECT count(*) FROM $table") di inbox_db"
}

# Urutan penting: pesan menunjuk percakapan dan tiketnya.
[ "$(psql -U "$POSTGRES_USER" -d auth_db -Atc "SELECT to_regclass('conversations') IS NOT NULL")" = t ] || { echo "auth_db tidak punya tabel lama, tidak ada yang disalin"; exit 0; }
copy notifications "id, user_id, event_id, type, title, body, link_url, is_read, created_at"
copy conversations "id, kind, space_id, space_title, space_slug, customer_id, owner_id, host_display_name, last_message_at, created_at"
copy messages "id, conversation_id, sender_id, body, is_read, created_at"
copy support_tickets "id, user_id, subject, category, status, created_at, updated_at, guest_name, guest_email, guest_phone, is_guest"
copy ticket_messages "id, ticket_id, sender_id, sender_role, body, created_at"
