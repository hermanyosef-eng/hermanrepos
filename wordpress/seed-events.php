<?php
// Data contoh untuk development (WORDPRESS_SEED_EVENTS=true). Tidak berjalan kalau sudah ada event.
if (get_posts(['post_type' => 'lockin_event', 'post_status' => 'any', 'numberposts' => 1])) {
    return;
}
require_once ABSPATH . 'wp-admin/includes/media.php';
require_once ABSPATH . 'wp-admin/includes/file.php';
require_once ABSPATH . 'wp-admin/includes/image.php';

$posters = [];
foreach (['photo-1598488035139-bdbb2231ce04', 'photo-1511379938547-c1f69419868d', 'photo-1519892300165-cb5542fb47c7'] as $photo) {
    // Gagal mengunduh (tanpa internet) berarti event tampil tanpa poster.
    $id = media_sideload_image("https://images.unsplash.com/$photo?w=900&q=70&auto=format&fit=crop&ext=.jpg", 0, 'Poster', 'id');
    if (!is_wp_error($id)) {
        $posters[] = $id;
    }
}

$names = ['Open Mic Malam Jumat', 'Workshop Podcast Pemula', 'Kelas Foto Produk', 'Jam Session Akustik', 'Diskusi Komunitas Kreator', 'Pameran Zine Lokal', 'Pelatihan Sound Engineering',
    'Bazar Karya Ilustrator', 'Nonton Bareng Film Pendek', 'Kelas Dansa Terbuka', 'Meetup Desainer', 'Lokakarya Merajut', 'Showcase Band Indie', 'Seminar Bisnis Kreatif'];
$venues = [['Kemang Creative Hub, Jakarta Selatan', 'kemang-creative-hub'], ['Dago Studio Collective, Bandung', 'dago-studio-collective']];
$today = new DateTime('today', new DateTimeZone('Asia/Jakarta'));

// Satu event kemarin (tersembunyi), sisanya tersebar ke depan; yang terakhir disematkan.
foreach (array_merge(['Acara yang Sudah Lewat'], $names) as $i => $name) {
    $day = (clone $today)->modify(($i === 0 ? '-1' : '+' . ($i * 3)) . ' days')->format('Y-m-d');
    [$venue, $space] = $venues[$i % 2];
    $id = wp_insert_post([
        'post_type' => 'lockin_event',
        'post_status' => 'publish',
        'post_title' => $name,
        'post_excerpt' => "$name di $venue. Terbuka untuk umum.",
        'post_content' => "<p>$name terbuka untuk umum. Datang 15 menit sebelum mulai.</p><p>Ini data contoh untuk development.</p>",
    ]);
    lockin_save_event($id, ['start' => "{$day}T19:00", 'end' => "{$day}T21:00", 'timezone' => 'Asia/Jakarta', 'venue' => $venue, 'space' => $space, 'pinned' => $i === count($names) ? '1' : '']);
    if ($posters) {
        set_post_thumbnail($id, $posters[$i % count($posters)]);
    }
}

echo "Data contoh event dibuat\n";
