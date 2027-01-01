# LockinSpace — Design System & Anti-AI Slop Guide

Dokumen ini adalah **sumber kebenaran tunggal (Single Source of Truth)** untuk seluruh UI/UX **LockinSpace**. Patuhi aturan di bawah ini secara ketat pada setiap halaman dan komponen frontend (Next.js + Tailwind CSS).

## 1. Anti-AI Slop Manifesto (Tetap Colorful, Bukan Norak)

Banyak antarmuka buatan AI terlihat murahan karena menumpuk gradasi neon di semua tempat. Kunci desain **LockinSpace** adalah **kanvas kaca yang tenang + aksen warna yang berani, tegas, dan fungsional** (gaya *Apple Music / Spotify / Linear*).

* ❌ **DILARANG** memakai gradasi pelangi generik (`from-purple-500 via-pink-500 to-blue-500`) di setiap tombol dan teks.

* ❌ **DILARANG** membuat UI terasa datar/hitam-putih kaku tanpa warna aksen.

* ❌ **DILARANG** memakai emoji sebagai pengganti ikon UI (gunakan `lucide-react` dengan ketebalan garis `strokeWidth={1.5}`–`1.75`).

* ❌ **DILARANG** menggunakan border hitam tebal (`border-black`, `border-2 border-zinc-900`) atau sudut siku tajam (`rounded-none`).

* ❌ **DILARANG** menulis teks *copywriting* generik ala AI (seperti *"Unlock the power of..."*, *"Seamless next-gen platform"*). Gunakan bahasa Indonesia yang santai, singkat, dan langsung ke inti.

* ❌ **DILARANG** menumpuk *badge*, *pill*, dan ikon di dalam satu kartu hingga sesak. Biarkan foto dan *whitespace* bernapas.

## 2. Arah Visual: iOS Frosted Glass x Colorful Metro Energy

Seluruh halaman (Home, Explore, Detail Space, My Bookings, Auth, Owner Dashboard, Admin Panel) menggabungkan **transparansi Apple Frosted Glass** dengan **energi warna Gen Z** pada tile kategori, status, dan ambient latar:

* **Latar Halaman (Canvas):**

  * **Light Mode:** `#F6F6F9` (porselen bersih) dengan *ambient glow* berwarna lembut di belakang kaca (soft violet, warm amber, dan hint cyan).

  * **Dark Mode:** `#09090B` (obsidian dalam) agar warna aksen dan foto ruangan menyala tajam.

* **Elevasi & Transparansi:**

  * Gunakan *backdrop blur* (`backdrop-blur-2xl`), latar semi-transparan (`bg-white/65 dark:bg-zinc-900/55`), dan *hairline highlight* (`border-white/60 dark:border-white/10`).

* **Radius Sudut (Squircle Rhythm):**

  * Panel utama, Card Booking, Modal, Bento Tile: `rounded-[28px]`

  * Galeri foto/video & kartu list: `rounded-[24px]`

  * Input, Dropdown, Slot Jam: `rounded-2xl`

  * Navbar, Floating Search Bar, Category Tabs, Tombol CTA, Theme Toggle: `rounded-full`

## 3. Palet Warna (Vibrant, Terkurasi & Konsisten)

Gunakan **netral `zinc` sebagai kerangka kaca**, lalu hadirkan **warna aksen hidup** untuk tombol utama, *highlight* kategori Metro UI, dan indikator status:

### A. Warna Inti & Aksen Utama

| Token | Light Mode | Dark Mode | Penggunaan |
| :--- | :--- | :--- | :--- |
| **Canvas** | `#F6F6F9` | `#09090B` | Latar belakang utama halaman |
| **Surface (Glass)** | `rgba(255, 255, 255, 0.65)` | `rgba(24, 24, 27, 0.55)` | Card, modal, panel |
| **Ink Primary** | `#18181B` (Zinc 900) | `#FAFAFA` (Zinc 50) | Judul, harga, teks utama |
| **Ink Secondary** | `#71717A` (Zinc 500) | `#A1A1AA` (Zinc 400) | Label, metadata, caption |
| **Brand Primary** | `#6D28D9` (Electric Violet) | `#CCFF00` (Acid Lime) | Tombol CTA utama, slot terpilih, tab aktif |
| **Brand Secondary** | `#B8860B` (Champagne Gold) | `#E5C07B` (Warm Gold) | Monogram `L & S`, aksen premium & rating |
| **Success / Open** | `#059669` (Emerald 600) | `#34D399` (Emerald 400) | Status `CONFIRMED`, badge `Buka`, slot tersedia |
| **Warning / Pending** | `#D97706` (Amber 600) | `#FBBF24` (Amber 400) | `PENDING_PAYMENT`, `PENDING_ADMIN`, notifikasi |
| **Danger** | `#E11D48` (Rose 600) | `#FB7185` (Rose 400) | Cancellation, error, status `Inactive` |
| **Muted / Disabled** | `opacity-45` + `line-through` | `opacity-40` + `line-through` | Slot penuh & tombol space nonaktif |

### B. Warna Kategori (Metro Bento Tiles & Category Chips)

Berikan identitas warna tegas pada masing-masing kategori agar halaman **Home / Explore** terasa hidup dan tidak monoton:

| Kategori | Warna Aksen (Solid / Badge) | Tint Latar (Soft Glass) |
| :--- | :--- | :--- |
| **Music Studio** | `#CCFF00` (Acid Lime — teks `#09090B`) | `bg-lime-400/15 text-lime-700 dark:text-lime-300` |
| **Photo Studio** | `#7C3AED` (Electric Violet) | `bg-violet-500/15 text-violet-700 dark:text-violet-300` |
| **Podcast Room** | `#0EA5E9` (Sky Cyan) | `bg-sky-500/15 text-sky-700 dark:text-sky-300` |
| **Meeting Room** | `#F59E0B` (Warm Amber) | `bg-amber-500/15 text-amber-700 dark:text-amber-300` |
| **Performance Hall** | `#F43F5E` (Vibrant Rose) | `bg-rose-500/15 text-rose-700 dark:text-rose-300` |
| **Dance Studio** | `#14B8A6` (Teal) | `bg-teal-500/15 text-teal-700 dark:text-teal-300` |
| **Workshop** | `#D946EF` (Fuchsia) | `bg-fuchsia-500/15 text-fuchsia-700 dark:text-fuchsia-300` |
| **Rooftop** | `#F97316` (Sunset Orange) | `bg-orange-500/15 text-orange-700 dark:text-orange-300` |

## 4. Tipografi

* **Display / Heading:** `Space Grotesk` atau `Plus Jakarta Sans` dengan *tight tracking* (`tracking-[-0.02em]`) agar terasa modern, bold, dan ekspresif.

* **Body:** `Plus Jakarta Sans` atau `Inter` yang bersih dan mudah dibaca.

* **Angka Harga & Jam (Tabular Numbers):** Wajib gunakan `tabular-nums` untuk harga per jam (`Rp650.000/jam`) dan slot waktu (`10.00 – 13.00`) agar sejajar rapi di grid dan tabel Finance.

* **Hierarki Jelas:**
  * Judul Halaman: `text-3xl md:text-4xl font-semibold tracking-tight`
  * Judul Card / Section: `text-lg font-semibold`
  * Label kecil di atas input/search: `text-[11px] font-semibold uppercase tracking-[0.08em] text-zinc-500`

## 5. Komponen Utama & Perilaku Interaktif

1. **Floating Navbar (`glass-pill`):**
   * Melayang di atas (`sticky top-4 mx-auto max-w-[88rem] z-50`; lebar ini juga dipakai isi dan footer situs publik).
   * Logo menggunakan `lockinspace-logo-light.svg` / `lockinspace-logo-dark.svg` tanpa bingkai tambahan.
   * Notification bell dengan badge angka berwarna `#E11D48` (Rose) saat ada notifikasi baru.
   * Theme toggle berbentuk lingkaran penuh (`rounded-full`) tanpa border kasar.

2. **Pill Kategori:**
   * Baris *pill* kategori horizontal (hanya di Explore)—*pill* aktif menampilkan warna kategorinya atau `Brand Primary`.

3. **Metro Bento Grid (Landing Page):**
   * Urutan: judul satu baris (tanpa tombol), banner (4:1 di layar lebar), satu mozaik "Live Tile", lalu bagian Ecosystem. Semua dalam satu wadah `max-w-7xl`.
   * Mozaik mencampur space (sematan admin, terlaris, paling dilihat, rating tertinggi), talent, dan event; tiap tile berlabel jenisnya. 2 kolom di ponsel, 4 di layar lebar, barisnya selalu penuh; lebih dari sepuluh bergeser sendiri tiap ±9 detik (berhenti saat disorot/disentuh) atau dengan panah. Tanpa link "lihat semua"; navigasi ada di navbar.
   * Foto tile berganti pelan (crossfade tiap ±4–6 detik, tidak serentak) dengan zoom Ken Burns; berhenti saat disentuh, disorot, atau difokus, dan diam bila `prefers-reduced-motion`.
   * Paling banyak tiga tile yang bergerak sekaligus. Event tanpa foto memakai poster tanggal besar.
   * Explore: pencarian dan pill kategori selalu terlihat; durasi, kapasitas, dan harga ada di balik tombol Filter (berangka jumlah filter aktif).
   * Di atas foto hanya scrim tipis di bawah berisi nama, keterangan (teks biasa), dan harga, serta chip gelap untuk jenis dan rating.
   * Ecosystem: tiga kartu setara berlatar putih, border `zinc-200`, `rounded-2xl`, terangkat dan berborder brand saat hover; tanpa latar warna pekat.
   * Kartu talent berfoto potret, 2 kolom di ponsel sampai 5 kolom di layar lebar; kartu space di Explore sampai 4 kolom.
   * Tile besar berisi foto/video *space* dengan *overlay gradient* tipis di bawah.
   * Tile kecil menonjolkan **warna tint kategori** agar ritme visual halaman terasa dinamis dan colorful.

4. **Galeri Detail Space (Min. 1 Video & 5 Foto):**
   * Semua item media menggunakan `rounded-[24px] overflow-hidden`.
   * Efek *hover zoom* halus (`transition-transform duration-500 hover:scale-[1.02]`).

5. **Slot Picker (Jam Buka–Tutup & Ketersediaan):**
   * Menampilkan badge jam operasional berwarna **Emerald** (`Buka 09.00 – 22.00`).
   * Slot tersedia: `rounded-2xl`, dapat diklik dengan feedback `active:scale-[0.97]`.
   * Slot terpilih: warna solid **Brand Primary** (`#6D28D9` di light mode, `#CCFF00` dengan teks gelap di dark mode).
   * Slot terisi: redup (`opacity-40 line-through cursor-not-allowed`).

6. **State Khusus (Inactive Spaceowner):**
   * Tombol Booking/Rebook berubah menjadi abu-abu solid lembut, `disabled`, dengan teks singkat *"Space sedang tidak aktif"*.

7. **Footer:**
   * **Bersih dari tautan admin.** Hanya berisi identitas singkat di kiri, dan tautan `About Us`, `Help`, `FAQs`, `Career`, `Privacy` di kanan.

## 6. Utility Classes Wajib (`app/globals.css`)

```css
.ios-canvas {
  @apply bg-[#F6F6F9] dark:bg-[#09090B] text-zinc-900 dark:text-zinc-50;
  background-image:
    radial-gradient(at 12% 14%, rgba(124, 58, 237, 0.14) 0px, transparent 42%),
    radial-gradient(at 88% 18%, rgba(204, 255, 0, 0.10) 0px, transparent 40%),
    radial-gradient(at 80% 85%, rgba(14, 165, 233, 0.10) 0px, transparent 45%),
    radial-gradient(at 20% 88%, rgba(244, 63, 94, 0.08) 0px, transparent 45%);
  background-attachment: fixed;
}

.glass-panel {
  @apply rounded-[28px] backdrop-blur-2xl backdrop-saturate-150
         bg-white/65 dark:bg-zinc-900/55
         border border-white/60 dark:border-white/10
         shadow-[0_12px_40px_rgba(0,0,0,0.06)] dark:shadow-[0_16px_48px_rgba(0,0,0,0.45)];
}

.glass-pill {
  @apply rounded-full backdrop-blur-xl backdrop-saturate-150
         bg-white/70 dark:bg-zinc-900/65
         border border-white/70 dark:border-white/10
         shadow-[0_8px_24px_rgba(0,0,0,0.05)] dark:shadow-[0_8px_24px_rgba(0,0,0,0.35)];
}

.glass-input {
  @apply rounded-2xl backdrop-blur-md
         bg-black/[0.04] dark:bg-white/[0.07]
         border border-transparent focus:border-violet-500/40 dark:focus:border-lime-300/40
         outline-none transition-all;
}
```