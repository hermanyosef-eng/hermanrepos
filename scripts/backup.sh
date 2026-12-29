#!/bin/sh
# Backup ketiga database. Tanpa argumen: berulang tiap BACKUP_INTERVAL_HOURS. "once": sekali saja.
# Dijalankan container db-backup; butuh PGHOST, PGUSER, dan PGPASSWORD.
set -u
dir=${BACKUP_DIR:-/backups}
keep=${BACKUP_KEEP_DAYS:-30}
hours=${BACKUP_INTERVAL_HOURS:-24}

backup() {
	stamp=$(date -u +%Y%m%d-%H%M%S)
	failed=0
	for db in auth_db space_db booking_db; do
		# Ditulis ke .part dulu, supaya dump yang terputus tidak pernah terlihat seperti backup yang utuh.
		if pg_dump -Fc -d "$db" -f "$dir/$db-$stamp.dump.part"; then
			mv "$dir/$db-$stamp.dump.part" "$dir/$db-$stamp.dump"
			echo "backup $db selesai: $db-$stamp.dump"
		else
			rm -f "$dir/$db-$stamp.dump.part"
			echo "backup $db GAGAL" >&2
			failed=1
		fi
	done
	# Yang lama baru dibuang kalau yang baru berhasil semua.
	[ "$failed" -eq 0 ] && find "$dir" -name '*.dump' -mtime +"$keep" -delete
	return "$failed"
}

if [ "${1:-}" = once ]; then
	backup
	exit
fi
while :; do
	backup
	sleep $((hours * 3600))
done
