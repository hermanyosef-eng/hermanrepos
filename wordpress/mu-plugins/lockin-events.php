<?php
/**
 * Plugin Name: LockinSpace Events
 * Description: Tipe konten Event dan REST API /wp-json/lockin/v1/events untuk halaman /events.
 */

defined('ABSPATH') || exit;

const LOCKIN_EVENT = 'lockin_event';
const LOCKIN_EVENTS_PER_PAGE = 12;
const LOCKIN_TIMEZONES = ['Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura', 'Asia/Kuala_Lumpur', 'Asia/Singapore'];
/** Waktu disimpan sebagai jam setempat acara, format yang sama dengan input datetime-local. */
const LOCKIN_TIME = '/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/';

add_action('init', function () {
    register_post_type(LOCKIN_EVENT, [
        'labels' => ['name' => 'Event', 'singular_name' => 'Event', 'add_new_item' => 'Tambah event', 'edit_item' => 'Ubah event'],
        'public' => false,
        'show_ui' => true,
        'show_in_rest' => true,
        'menu_icon' => 'dashicons-calendar-alt',
        'supports' => ['title', 'editor', 'excerpt', 'thumbnail'],
    ]);
});
add_action('after_setup_theme', fn() => add_theme_support('post-thumbnails'));

/**
 * Menyimpan data jadwal satu event, dipakai formulir wp-admin dan data contoh.
 * Jam selesai yang kosong atau sebelum jam mulai disamakan dengan jam mulai.
 */
function lockin_save_event(int $id, array $in): void
{
    $start = preg_match(LOCKIN_TIME, $in['start'] ?? '') ? $in['start'] : '';
    $end = preg_match(LOCKIN_TIME, $in['end'] ?? '') && $in['end'] >= $start ? $in['end'] : $start;
    $zone = in_array($in['timezone'] ?? '', LOCKIN_TIMEZONES, true) ? $in['timezone'] : LOCKIN_TIMEZONES[0];
    // Event hilang dari website mulai tengah malam sesudah hari terakhirnya, menurut zona waktu acara.
    $expires = $start ? (new DateTime(substr($end, 0, 10) . ' 00:00', new DateTimeZone($zone)))->modify('+1 day')->getTimestamp() : 0;
    $link = esc_url_raw(trim($in['link'] ?? ''), ['https']);
    foreach ([
        'start' => $start,
        'end' => $end,
        'tz' => $zone,
        'expires' => $expires,
        'venue' => sanitize_text_field($in['venue'] ?? ''),
        'space' => sanitize_title($in['space'] ?? ''),
        'link' => $link,
        'pinned' => empty($in['pinned']) ? '0' : '1',
    ] as $key => $value) {
        update_post_meta($id, "_lockin_$key", $value);
    }
}

add_action('add_meta_boxes', function () {
    add_meta_box('lockin_event', 'Jadwal dan lokasi', 'lockin_event_box', LOCKIN_EVENT, 'normal', 'high');
});

function lockin_event_box(WP_Post $post): void
{
    $meta = fn(string $key) => (string) get_post_meta($post->ID, "_lockin_$key", true);
    wp_nonce_field('lockin_event', 'lockin_event_nonce');
    $field = function (string $label, string $name, string $type, string $value, string $hint = '') {
        printf(
            '<p><label><strong>%s</strong><br><input type="%s" name="lockin[%s]" value="%s" class="regular-text"></label>%s</p>',
            esc_html($label),
            esc_attr($type),
            esc_attr($name),
            esc_attr($value),
            $hint ? '<br><span class="description">' . esc_html($hint) . '</span>' : ''
        );
    };
    $field('Mulai', 'start', 'datetime-local', $meta('start'), 'Wajib. Event tanpa jam mulai tidak tampil.');
    $field('Selesai', 'end', 'datetime-local', $meta('end'), 'Event hilang dari website sehari setelah tanggal ini.');
    echo '<p><label><strong>Zona waktu</strong><br><select name="lockin[timezone]">';
    foreach (LOCKIN_TIMEZONES as $zone) {
        printf('<option %s>%s</option>', selected($meta('tz'), $zone, false), esc_html($zone));
    }
    echo '</select></label></p>';
    $field('Lokasi', 'venue', 'text', $meta('venue'), 'Nama tempat, misalnya Kemang Creative Hub, Jakarta Selatan.');
    $field('Slug space (opsional)', 'space', 'text', $meta('space'), 'Bagian terakhir alamat halaman space, untuk tombol "Lihat space".');
    $field('Link pendaftaran atau tiket (opsional)', 'link', 'url', $meta('link'), 'Hanya https.');
    printf(
        '<p><label><input type="checkbox" name="lockin[pinned]" value="1" %s> <strong>Sematkan</strong> di urutan teratas</label></p>',
        checked($meta('pinned'), '1', false)
    );
}

add_action('save_post_' . LOCKIN_EVENT, function (int $id) {
    if (!isset($_POST['lockin_event_nonce']) || !wp_verify_nonce(sanitize_key($_POST['lockin_event_nonce']), 'lockin_event')) {
        return; // Disimpan dari tempat lain (quick edit, autosave): jadwal yang ada dibiarkan.
    }
    if (current_user_can('edit_post', $id)) {
        lockin_save_event($id, array_map('strval', wp_unslash((array) ($_POST['lockin'] ?? []))));
    }
});

function lockin_event_data(WP_Post $post): array
{
    $meta = fn(string $key) => (string) get_post_meta($post->ID, "_lockin_$key", true);
    $image = get_the_post_thumbnail_url($post, 'large');
    return [
        'slug' => $post->post_name,
        'title' => get_the_title($post),
        'excerpt' => get_the_excerpt($post),
        'html' => apply_filters('the_content', $post->post_content),
        'start' => $meta('start'),
        'end' => $meta('end'),
        'timezone' => $meta('tz'),
        'venue' => $meta('venue'),
        'space_slug' => $meta('space'),
        'link' => $meta('link'),
        'pinned' => $meta('pinned') === '1',
        'image' => $image ?: '',
    ];
}

/** Event terbit yang belum lewat. Disematkan dulu, lalu yang tanggalnya paling dekat. */
function lockin_events_query(array $extra, array $meta = []): WP_Query
{
    return new WP_Query($extra + [
        'post_type' => LOCKIN_EVENT,
        'post_status' => 'publish',
        'meta_query' => $meta + [
            'expires' => ['key' => '_lockin_expires', 'value' => time(), 'compare' => '>', 'type' => 'NUMERIC'],
            'pinned' => ['key' => '_lockin_pinned', 'compare' => 'EXISTS'],
            'start' => ['key' => '_lockin_start', 'compare' => 'EXISTS'],
        ],
        'orderby' => ['pinned' => 'DESC', 'start' => 'ASC'],
    ]);
}

add_action('rest_api_init', function () {
    register_rest_route('lockin/v1', '/events', [
        'methods' => 'GET',
        'permission_callback' => '__return_true',
        'callback' => function (WP_REST_Request $request) {
            $date = (string) $request->get_param('date');
            // Tanggal tertentu: acara yang sedang berlangsung pada hari itu, termasuk yang berhari-hari.
            $on = preg_match('/^\d{4}-\d{2}-\d{2}$/', $date) ? [
                'from' => ['key' => '_lockin_start', 'value' => $date . 'T23:59', 'compare' => '<='],
                'until' => ['key' => '_lockin_end', 'value' => $date . 'T00:00', 'compare' => '>='],
            ] : [];
            $query = lockin_events_query([
                'paged' => max(1, (int) $request->get_param('page')),
                'posts_per_page' => min(100, max(1, (int) ($request->get_param('per_page') ?: LOCKIN_EVENTS_PER_PAGE))),
            ], $on);
            return ['events' => array_map('lockin_event_data', $query->posts), 'total_pages' => (int) $query->max_num_pages];
        },
    ]);
    register_rest_route('lockin/v1', '/events/(?P<slug>[a-z0-9\-%]+)', [
        'methods' => 'GET',
        'permission_callback' => '__return_true',
        'callback' => function (WP_REST_Request $request) {
            $query = lockin_events_query(['name' => sanitize_title($request['slug']), 'posts_per_page' => 1]);
            return $query->posts ? lockin_event_data($query->posts[0]) : new WP_Error('not_found', 'Event tidak ditemukan', ['status' => 404]);
        },
    ]);
});
