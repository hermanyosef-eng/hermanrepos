#!/bin/sh
# Dijalankan service wordpress-init setiap `docker compose up`. Instalasi yang sudah ada tidak diubah.
set -eu
cd /var/www/html

if ! wp core is-installed; then
  wp core install --url="${NEXT_PUBLIC_WORDPRESS_API_URL%/wp-json/*}" --title=LockinSpace --skip-email \
    --admin_user="$WORDPRESS_ADMIN_USER" --admin_password="$WORDPRESS_ADMIN_PASSWORD" --admin_email="$WORDPRESS_ADMIN_EMAIL"
  # Buang contoh bawaan ("Hello world!", "Sample Page") supaya tidak tampil di /blog.
  # shellcheck disable=SC2046
  wp post delete $(wp post list --post_type=post,page --post_status=any --format=ids) --force
  wp term update category 1 --name=Artikel --slug=artikel
  wp term create category Pemberitahuan --slug=pemberitahuan
  wp option update timezone_string Asia/Jakarta
  wp option update default_comment_status closed
fi

# Alamat /wp-json hanya aktif kalau permalink bukan mode "plain".
if [ -z "$(wp option get permalink_structure)" ]; then
  wp rewrite structure '/%postname%/'
fi
# Contoh event dan halaman Contact Us, hanya untuk development.
if [ "${WORDPRESS_SEED_EVENTS:-}" = "true" ]; then
  wp eval-file /seed-events.php
fi
echo "WordPress siap"
