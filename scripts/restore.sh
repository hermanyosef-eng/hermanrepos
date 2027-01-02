#!/bin/sh
# Memulihkan satu database dari file backup. Isi database itu DIGANTI. Hentikan dulu service yang memakainya.
#   docker compose exec db-backup sh /scripts/restore.sh auth_db auth_db-YYYYMMDD-HHMMSS.dump
set -eu
case "${1:-}" in
auth_db | space_db | booking_db | inbox_db | cms_db) ;;
*) echo "pemakaian: restore.sh auth_db|space_db|booking_db|inbox_db|cms_db nama-file.dump" >&2 && exit 2 ;;
esac
file="${BACKUP_DIR:-/backups}/$(basename "${2:?nama file backup belum diisi}")"
[ -f "$file" ] || { echo "file tidak ditemukan: $file" >&2 && exit 2; }
# Satu transaksi: kalau gagal di tengah, database lama tetap utuh.
pg_restore --clean --if-exists --single-transaction --exit-on-error -d "$1" "$file"
echo "$1 dipulihkan dari $(basename "$file")"
