import type { Country } from "./address";
import type { Currency } from "./money";

export type Role = "superadmin" | "co_admin" | "spaceowner" | "customer";

/** Jenis hosting mitra, terpisah dari role. */
export type Capability = "spaces" | "events" | "experiences";

export interface User {
  id: string;
  full_name: string;
  username: string | null;
  email: string;
  role: Role;
  is_verified: boolean;
  /** Boleh menyewakan space. Customer yang mengaktifkannya tetap ber-role customer. */
  is_spaceowner: boolean;
  /** Jenis hosting yang aktif. Sesi lama belum memilikinya; baca lewat capabilities() di lib/roles. */
  partner_capabilities?: Capability[];
  /** Nama publik sebagai customer. null: nama asli yang disingkat. */
  display_name: string | null;
  /** Nama publik sebagai space owner. null: Host LockinSpace. */
  owner_display_name: string | null;
  avatar_url: string | null;
  phone_verified?: boolean;
  /** false hanya untuk akun Google/Apple baru. Sesi yang dibuat sebelum fitur ini tidak memilikinya. */
  profile_completed?: boolean;
}

/** Token-nya tidak ada di sini: backend menyimpannya di cookie HttpOnly yang tidak bisa dibaca skrip. */
export interface Session {
  expires_in: number;
  /** Diisi setSession, dalam milidetik. */
  expires_at?: number;
  user: User;
}

export interface Category {
  id: string;
  name: string;
  slug: string;
  /** Nama ikon lucide, atau kosong. */
  icon: string;
}

/** Kategori di panel admin, termasuk yang nonaktif. */
export interface AdminCategory extends Category {
  is_highlighted: boolean;
  is_active: boolean;
  display_order: number;
}

export interface Media {
  media_type: "VIDEO" | "IMAGE";
  url: string;
  sort_order: number;
}

export interface OperatingHours {
  /** 0 = Minggu ... 6 = Sabtu. Hari yang tidak ada di daftar berarti tutup. */
  day_of_week: number;
  open_time: string;
  close_time: string;
}

export interface SlotOption {
  start_time: string;
  end_time: string;
  available: boolean;
  reason?: "PAST" | "OUTSIDE_HOURS" | "BOOKED" | "UNAVAILABLE";
  /** Harga sewa slot ini sepanjang durasi yang dipilih. */
  price?: number;
}

export interface Availability {
  date: string;
  timezone: string;
  is_closed: boolean;
  open_time?: string;
  close_time?: string;
  duration_hours: number;
  total_price: number;
  currency: Currency;
  slots: SlotOption[];
}

/** Aturan yang ditentukan owner per space. Booking menyimpan salinannya sendiri sejak dibuat. */
export interface BookingPolicy {
  reschedule_deadline_days: number;
  /** Batal sampai sekian hari sebelum jadwal tidak kena denda. */
  cancel_free_days_before: number;
  /** Persen dari harga sewa setelah diskon; seluruhnya untuk owner. */
  late_cancel_penalty_percent: number;
}

export interface Space extends BookingPolicy {
  id: string;
  provider_id: string;
  category_id: string;
  category_name: string;
  category_slug: string;
  title: string;
  slug: string;
  description: string;
  area_sqm: number;
  max_capacity: number;
  price_per_hour: number;
  currency: Currency;
  min_duration_hours: number;
  /** Jeda antar booking. */
  buffer_minutes: number;
  duration_step_hours: number;
  /** Nama kota untuk kartu dan filter; diisi backend dari regency_district. */
  location_city: string;
  /** Jalan dan nomor. Alamat utuh dirangkai fullAddress(). */
  address: string;
  /** Nama host khusus space ini. Kosong: nama host di akun pemiliknya. Yang tampil ke publik ada di owner. */
  host_display_name: string;
  /** Nomor khusus lokasi ini, hanya dikirim ke pemiliknya. */
  contact_phone?: string;
  country: "ID" | "AU" | "JP";
  province_state: string;
  regency_district: string;
  subdistrict: string;
  postal_code: string;
  po_box: string;
  /** Room yang aktif; selalu ada minimal satu. Harga, kapasitas, dan durasi minimal di atas adalah ringkasannya. */
  rooms: Room[];
  /** 0 kalau belum ada ulasan. */
  avg_rating: number;
  review_count: number;
  is_active: boolean;
  /** null berarti belum pernah disetujui admin. */
  approved_at: string | null;
  /** false jika pemiliknya nonaktif: detail masih bisa dibuka, tetapi tidak bisa dibooking. */
  is_available: boolean;
  /** Dijeda pemiliknya sendiri, terpisah dari persetujuan admin. */
  is_paused: boolean;
  /** Hanya ada selama space diturunkan admin. */
  takedown_reason?: string;
  addon_kinds?: AddonCategory[];
  media: Media[];
  timezone: string;
  operating_hours: OperatingHours[];
  latitude: number | null;
  longitude: number | null;
  google_maps_url: string;
  /** Hanya ada di halaman detail. */
  owner?: { name: string; avatar_url: string | null };
}

/** Ruangan yang dibooking. Alamat, jam operasional, dan mata uangnya mengikuti space. */
/** Persen naik (positif) atau turun pada hari (0 = Minggu) dan jam tertentu. */
export interface PriceRule {
  days: number[];
  from: number;
  to: number;
  percent: number;
}

export interface Pricing {
  price_rules: PriceRule[];
  last_minute_percent: number;
}

export interface Room extends Partial<Pricing> {
  id: string;
  space_id: string;
  name: string;
  /** Slug kategori. */
  category: string;
  category_name: string;
  category_icon: string;
  description: string;
  area_sqm: number | null;
  capacity: number;
  price_per_hour: number;
  min_duration_hours: number;
  duration_step_hours: number;
  buffer_minutes: number;
  is_active: boolean;
  status?: RoomStatus;
  status_note?: string;
  /** "YYYY-MM-DD" waktu setempat; kosong berarti tanpa batas. */
  closed_from?: string;
  closed_until?: string;
}

export type RoomStatus = "AVAILABLE" | "MAINTENANCE" | "CLOSED";

/** Jawaban GET /geo/me. country kosong kalau tidak dikenali; currency kosong kalau LockinSpace belum ada di sana. */
export interface Region {
  country: string;
  supported: boolean;
  currency: Currency | "";
}

export interface City {
  name: string;
  country: Space["country"];
}

export interface LandingTile {
  id: string;
  space_id: string;
  title_override: string;
  col_span: number;
  row_span: number;
  order_index: number;
  is_visible: boolean;
  space: Space;
}

export const BANNER_CATEGORIES = ["seasonal", "promo", "announcement", "other"] as const;

/** Banner di atas halaman utama. */
export interface Banner {
  id: string;
  /** Dipakai sebagai alt text. */
  title: string;
  category: (typeof BANNER_CATEGORIES)[number];
  image_url: string;
  image_width: number;
  image_height: number;
  /** null berarti tidak bisa diklik. */
  link_url: string | null;
  open_in_new_tab: boolean;
  /** Waktu kedaluwarsa; null berarti tanpa batas. */
  ends_at: string | null;
}

export interface AdminBanner extends Banner {
  display_order: number;
  is_active: boolean;
  starts_at: string | null;
}

export interface BannerList {
  banners: AdminBanner[];
  active_count: number;
  max_active: number;
}

export interface Booking {
  /** Jawaban reschedule ke jam yang lebih mahal: bayar dulu, jadwal belum pindah. */
  charge?: Charge;
  start_time: string;
  end_time: string;
  id: string;
  space_id: string;
  space_title: string;
  duration_hours: number;
  total_price: number;
  /** Tidak pernah dikembalikan. */
  admin_fee_amount: number;
  card_fee_amount?: number;
  currency: Currency;
  /** Zona waktu space saat dibooking. */
  timezone: string;
  status: "PENDING_PAYMENT" | "CONFIRMED" | "CHECKED_IN" | "CANCELLED" | "COMPLETED";
}

export interface Cancellation {
  id: string;
  booking_id: string;
  requester_role: "customer" | "spaceowner";
  reason: string;
  status: "PENDING_OWNER" | "PENDING_CUSTOMER" | "PENDING_ADMIN" | "APPROVED" | "REJECTED";
  /** Alasan penolakan. null kalau tidak ditolak, atau ditolak sebelum alasannya diwajibkan. */
  response_note: string | null;
  created_at: string;
}

/** Rincian harga satu booking dari backend. Semua angka dalam satuan utuh mata uang space. */
export interface Price {
  /** Potongannya dari diskon last-minute, bukan voucher. */
  last_minute?: boolean;
  subtotal_amount: number;
  discount_amount: number;
  admin_fee_amount: number;
  /** Persen, misalnya 11. */
  tax_rate: number;
  tax_amount: number;
  total_paid_amount: number;
  voucher_code: string | null;
  /** Hanya terisi kalau membayar dengan kartu kredit. */
  card_fee_amount?: number;
  addon_amount?: number;
  addons?: AddonLine[];
  /** Pilihan metode bayar. Kosong berarti dipilih di halaman payment gateway. */
  methods?: PaymentMethod[];
}

export type PaymentMethod = "qris" | "va" | "card" | "balance";

export type WithdrawalStatus = "PENDING" | "PROCESSING" | "PAID" | "REJECTED";

export interface Withdrawal {
  id: string;
  user_name: string;
  currency: Currency;
  amount: number;
  fee: number;
  bank_name: string;
  account_number: string;
  account_holder_name: string;
  status: WithdrawalStatus;
  note: string;
  created_at: string;
}

export interface Wallet {
  rules: { currency: Currency; min_topup: number; min_withdrawal: number; withdrawal_fee: number; max_balance: number }[];
  verified: boolean;
  topup_enabled: boolean;
  withdrawals: Withdrawal[];
}

export interface Voucher extends VoucherRules {
  room_ids: string[];
  id: string;
  code: string;
  name: string;
  discount_percent: number;
  free_addon_id?: string | null;
  free_addon_name?: string;
  max_discount_amount: number | null;
  min_transaction: number;
  currency: Currency;
  usage_limit: number | null;
  used_count: number;
  /** null berarti semua space owner. */
  space_id: string | null;
  starts_at: string | null;
  ends_at: string | null;
  is_active: boolean;
  /** Jumlah owner yang memakai voucher platform ini. */
  activations: number;
  /** Owner yang sedang login memakainya. */
  activated: boolean;
  is_public: boolean;
  description: string;
  terms: string;
  image_url: string;
}

export interface VoucherWindow {
  /** 0 = Minggu; kosong berarti setiap hari. */
  days: number[];
  /** HH:MM; `to` "00:00" berarti tengah malam. */
  from: string;
  to: string;
}

/** Syarat pemakaian voucher; nilai kosong berarti tidak dibatasi. */
export interface VoucherRules {
  /** Booking harus muat di salah satunya. */
  windows: VoucherWindow[];
  min_hours: number;
}

export interface PromoSpace {
  id: string;
  title: string;
  slug: string;
  city: string;
  image_url: string;
  currency: Currency;
  price_from: number;
}

/** Voucher publik seperti yang dilihat customer. */
export interface Promo extends VoucherRules {
  /** Kosong berarti semua room. */
  room_names: string[];
  code: string;
  name: string;
  discount_percent: number;
  free_addon_id?: string | null;
  free_addon_name?: string;
  max_discount_amount: number | null;
  min_transaction: number;
  currency: Currency;
  starts_at: string | null;
  ends_at: string | null;
  description: string;
  terms: string;
  image_url: string;
  funded_by: "admin" | "spaceowner";
  /** null berarti tanpa kuota. */
  remaining: number | null;
  spaces: PromoSpace[];
}

export interface CommissionTier {
  currency: Currency;
  min_monthly_revenue: number;
  max_monthly_revenue: number | null;
  /** Persen, 10 sampai 25. */
  commission_rate: number;
}

export interface FinanceReport {
  year: number;
  month: number;
  /** Satu baris per mata uang. Dari booking yang batal, hanya uang yang tidak kembali ke customer yang ikut dihitung. */
  totals: {
    currency: Currency;
    transactions: number;
    subtotal_amount: number;
    addon_amount: number;
    platform_discount: number;
    owner_discount: number;
    admin_fee_amount: number;
    tax_amount: number;
    commission_amount: number;
    /** Sudah termasuk di owner_net_amount. */
    cancel_penalty_amount: number;
    owner_net_amount: number;
    refunds: number;
    refunded_amount: number;
  }[];
  /** Dibatasi 200 baris; file unduhan memuat semuanya. */
  transactions: {
    booking_id: string;
    invoice_number: string;
    paid_at: string;
    space_title: string;
    currency: Currency;
    timezone: string;
    subtotal_amount: number;
    addon_amount: number;
    platform_discount: number;
    owner_discount: number;
    admin_fee_amount: number;
    tax_amount: number;
    total_paid_amount: number;
    commission_rate: number;
    commission_amount: number;
    cancel_penalty_amount: number;
    owner_net_amount: number;
    refund_amount: number;
    cancelled: boolean;
    payout_status: Transaction["payout_status"];
  }[];
  /** Hanya untuk owner. */
  tiers?: {
    currency: Currency;
    revenue_30_days: number;
    commission_rate: number;
    min_monthly_revenue: number;
    /** Kosong di tier terakhir. */
    next: CommissionTier | null;
  }[];
  /** Hanya di laporan admin. */
  tickets?: TicketRevenue[];
}

/** Pembagian uang kalau booking dibatalkan sekarang. */
export interface Settlement {
  days_before: number;
  is_late: boolean;
  cancel_penalty_amount: number;
  refund_amount: number;
  /** Tidak dikembalikan, begitu juga pajaknya. */
  admin_fee_amount: number;
  tax_amount: number;
}

export interface MyBooking extends Booking, BookingPolicy {
  /** Rincian harga yang tersimpan di booking, termasuk tagihan susulan yang sudah lunas. */
  subtotal_amount?: number;
  discount_amount?: number;
  voucher_code?: string | null;
  tax_rate?: number;
  tax_amount?: number;
  created_at?: string;
  /** Kode pintu dan petunjuk masuk; kosong kalau tidak ada atau belum boleh dilihat. */
  access_note?: string;
  addons?: AddonLine[];
  payment_method?: string;
  can_order?: boolean;
  billing?: { company_name: string; tax_id: string; address: string };
  /** Sudah lunas dan masih dalam 7 hari setelah sesi. */
  can_bill?: boolean;
  room_id: string;
  space_address: string;
  can_reschedule: boolean;
  /** null kalau booking tidak bisa dibatalkan langsung. */
  cancel_quote: Settlement | null;
  /** Jadwal saat booking dibuat. Denda dihitung dari yang lebih awal antara ini dan start_time. */
  original_start_at: string;
  reschedule_count: number;
  /** Terisi setelah dibatalkan. */
  cancel_penalty_amount: number;
  refund_amount: number;
  /** Terisi setelah booking dibayar. */
  invoice_number: string | null;
  /** Jam tiketnya pertama di-scan pemilik space. */
  checked_in_at: string | null;
  /** Batas waktu bayar; null kalau tidak sedang menunggu pembayaran atau waktunya sudah habis. */
  payable_until: string | null;
  /** Sudah selesai dan belum diulas. */
  can_review: boolean;
  /** Kosong jika halaman space tidak bisa dibuka. */
  space_slug: string;
  space_available: boolean;
  /** Masih melayani booking yang sudah ada. Tetap true saat space-nya dijeda. */
  space_serving: boolean;
  /** null kalau belum dibayar, sudah selesai, dibatalkan, atau host tidak mengisinya. */
  host_contact: { phone: string; email: string } | null;
  cancellation: Cancellation | null;
}

/** Ringkasan booking untuk check-in di lokasi, tanpa nominal uang. */
export interface CheckinTicket {
  booking_id: string;
  invoice_number: string | null;
  space_title: string;
  start_time: string;
  end_time: string;
  duration_hours: number;
  timezone: string;
  status: Booking["status"];
  checked_in_at: string | null;
}

export interface CheckinResult extends CheckinTicket {
  customer_name: string;
  already_checked_in: boolean;
}

export interface SelfCheckinResult extends CheckinTicket {
  already_checked_in: boolean;
}

/** Isi halaman yang dibuka customer dari QR di lokasi. */
export interface SelfCheckin {
  space_title: string;
  timezone: string;
  /** null kalau belum ada booking yang bisa check-in sekarang. */
  booking: CheckinTicket | null;
  next_start_time: string | null;
  opens_at: string | null;
}

export interface CheckinSettings {
  space_title: string;
  checkin_code: string;
  staff_pin_set: boolean;
  staff_pin_updated_at: string | null;
  customer_url: string;
  staff_url: string;
}

export interface StaffSession {
  token: string;
  expires_at: string;
}

export interface StaffBooking {
  id: string;
  booking_code: string;
  room_name: string;
  customer_display_name: string;
  start_at: string;
  end_at: string;
  status: Booking["status"];
  checked_in_at: string | null;
}

export interface StaffDay {
  space_title: string;
  timezone: string;
  bookings: StaffBooking[];
}

export interface Review {
  id: string;
  /** Kosong kalau namanya sedang tidak bisa dimuat. */
  reviewer_name: string;
  /** Kosong kalau space-nya hanya punya satu room. */
  room_name: string;
  rating: number;
  comment: string;
  photo_urls: string[];
  owner_reply: string | null;
  owner_replied_at: string | null;
  created_at: string;
  space_title: string;
  space_slug: string;
}

export interface ReviewPage {
  reviews: Review[];
  total: number;
  has_more: boolean;
}

export interface CancellationDetail extends Cancellation {
  booking: Booking;
  customer_name: string;
  owner_name: string;
}

export interface AdminNotifications {
  count: number;
  cancellations: CancellationDetail[];
}

interface SpaceStats {
  total_bookings: number;
  active_bookings: number;
  pending_cancellations: number;
}

export interface Analytics extends SpaceStats {
  total_views: number;
  spaces: (SpaceStats & { space_id: string; title: string; slug: string; views: number })[];
  /** Pendapatan bersih, satu entri per mata uang. month berbentuk "2026-12". */
  revenue: { currency: Currency; this_month: number; months: { month: string; revenue: number }[] }[];
  /** Okupansi dan jam terbooking dihitung untuk bulan berjalan. */
  occupancy_percent: number;
  booked_hours: number;
  rooms: { room_id: string; name: string; space_title: string; booked_hours: number; open_hours: number; occupancy_percent: number }[];
  peak_hours: { hour: number; bookings: number }[];
}

export interface PlatformAnalytics {
  currency: Currency;
  gmv: number;
  success: number;
  /** Dibatalkan setelah dibayar. */
  cancelled: number;
  voucher_subsidy: number;
  voucher_attempts: number;
  voucher_success: number;
  voucher_conversion_percent: number;
  months: { month: string; gmv: number; success: number; cancelled: number }[];
  vouchers: { code: string; funded_by: "admin" | "spaceowner" | ""; attempts: number; success: number; conversion_percent: number }[];
}

export type PayoutStatus = "PENDING" | "PROCESSING" | "PAID" | "REJECTED";

export interface Payout {
  id: string;
  bank_name: string;
  /** Untuk owner hanya empat angka terakhirnya yang terlihat. */
  account_number: string;
  account_holder: string;
  currency: Currency;
  amount: number;
  status: PayoutStatus;
  admin_note: string | null;
  processed_at: string | null;
  created_at: string;
  owner_id: string;
  owner_name?: string;
}

export interface OwnerPayouts {
  balances: { currency: Currency; available: number }[];
  kyc_verified: boolean;
  bank_account: { bank_name: string; account_number: string; account_holder_name: string; is_verified: boolean } | null;
  payouts: Payout[];
}

export interface Transaction {
  booking_id: string;
  space_title: string;
  customer_name: string;
  start_time: string;
  end_time: string;
  duration_hours: number;
  amount: number;
  currency: Currency;
  timezone: string;
  payment_ref: string | null;
  /** Lebih dari 0 berarti booking batal dan amount adalah dendanya. */
  cancel_penalty_amount: number;
  payout_status: "HELD" | "READY" | "REFUNDED";
  cancellation_status: Cancellation["status"] | null;
}

export interface Finance {
  /** Satu baris per mata uang; kosong kalau belum ada transaksi. */
  totals: { currency: Currency; total_revenue: number; pending_payout: number; total_refunded: number }[];
  /** false berarti semua payout ditahan sampai identitas owner disetujui admin. */
  kyc_verified: boolean;
  transactions: Transaction[];
}

export interface UserView {
  id: string;
  name: string;
  username: string | null;
  email: string;
  location: string | null;
  phone: string | null;
  role: Role;
  is_active: boolean;
  created_at: string;
  is_spaceowner: boolean;
  partner_capabilities?: Capability[];
  /** Nama publik sebagai customer. null: nama asli yang disingkat. */
  display_name: string | null;
  /** Nama publik sebagai space owner. null: Host LockinSpace. */
  owner_display_name: string | null;
  /** Kontak brand untuk customer yang sudah membayar, terpisah dari phone dan email pribadi. */
  owner_contact_phone: string | null;
  owner_contact_email: string | null;
  avatar_url: string | null;
}

export interface BalanceTransaction {
  id: string;
  type: "REFUND_CREDIT" | "BOOKING_DEBIT" | "TOPUP" | "WITHDRAWAL" | "WITHDRAWAL_RETURN" | "TALENT_VERIFICATION";
  /** Selalu positif; arahnya ditentukan type. */
  amount: number;
  currency: Currency;
  booking_id: string | null;
  /** Nama space. */
  description: string;
  balance_after: number;
  created_at: string;
}

/** Saldo customer, terpisah dari pendapatan space owner. */
export interface Balance {
  /** Satu baris per mata uang; kosong kalau belum pernah ada mutasi. */
  balances: { currency: Currency; balance: number }[];
  transactions: BalanceTransaction[];
}

export type KycStatus = "PENDING" | "VERIFIED" | "REJECTED";

export interface Profile extends UserView {
  residential_address?: string | null;
  is_verified: boolean;
  phone_verified: boolean;
  profile_completed: boolean;
  /** false untuk akun yang dibuat lewat Google atau Apple. */
  has_password: boolean;
  kyc_status: KycStatus | null;
  /** Hanya terisi untuk co_admin. */
  password_expires_at: string | null;
  /** null berarti belum dipilih. */
  registered_country: Country | null;
}

export type DocumentType = "KTP" | "PASSPORT" | "DRIVER_LICENSE" | "PHOTO_ID" | "MY_NUMBER" | "RESIDENCE_CARD" | "MYKAD" | "NRIC";

export interface Kyc {
  id: string;
  country: Country;
  document_type: DocumentType;
  /** Untuk pemiliknya hanya empat karakter terakhir yang terbaca. */
  id_number: string;
  full_name: string;
  address: string;
  details: KtpDetails;
  /** Path API yang butuh login, bukan alamat gambar publik. */
  id_document_url: string;
  selfie_with_id_url: string;
  /** Urutannya depan, kiri, kanan. */
  photo_360_url: string[];
  status: KycStatus;
  rejection_reason: string | null;
  submitted_at: string;
  /** Foto dan nomor lengkap sudah dihapus sesudah disetujui. */
  file_deleted_at?: string | null;
}

export interface KycReview extends Kyc {
  user_name: string;
  user_email: string;
  user_role: Role;
}

export interface Bank {
  code: string;
  name: string;
}

export interface BankAccount {
  id: string;
  bank_name: string;
  account_number: string;
  account_holder_name: string;
  /** false: bank-nya belum mengonfirmasi rekening ini. */
  is_verified: boolean;
  is_primary: boolean;
}

export interface AppNotification {
  id: string;
  type: string;
  title: string;
  body: string;
  link_url: string;
  is_read: boolean;
  created_at: string;
}

export interface NotificationList {
  unread_count: number;
  notifications: AppNotification[];
}

export interface Conversation {
  /** space_title dan space_slug milik talent kalau kind-nya talent. */
  kind?: "space" | "talent";
  id: string;
  space_id: string;
  space_title: string;
  space_slug: string;
  customer_id: string;
  owner_id: string;
}

export interface ConversationView extends Conversation {
  other_name: string;
  other_avatar_url: string | null;
  other_active: boolean;
  last_message: string;
  last_message_at: string | null;
  unread_count: number;
}

export interface ChatMessage {
  id: string;
  sender_id: string;
  body: string;
  is_read: boolean;
  created_at: string;
}

export interface MessagePage {
  messages: ChatMessage[];
  has_more: boolean;
}

export type TicketStatus = "OPEN" | "IN_PROGRESS" | "RESOLVED" | "CLOSED";
export type TicketCategory = "booking" | "payment" | "refund" | "account" | "talent" | "other";

/** guest: pengirim tiket tanpa akun. */
export type TicketRole = Role | "guest";

export interface Ticket {
  id: string;
  /** null untuk tamu. */
  user_id: string | null;
  user_name: string;
  user_role: TicketRole;
  is_guest: boolean;
  guest_name: string | null;
  guest_email: string | null;
  guest_phone: string | null;
  subject: string;
  category: TicketCategory;
  status: TicketStatus;
  created_at: string;
  updated_at: string;
}

export interface TicketMessage {
  id: string;
  sender_id: string | null;
  sender_name: string;
  sender_role: TicketRole;
  body: string;
  created_at: string;
}

export interface TicketDetail extends Ticket {
  messages: TicketMessage[];
}

export type BlogCategory = "help" | "faq" | "privacy" | "pemberitahuan" | "artikel";

/** Halaman /info yang diedit di /admin/pages, satu per bahasa. */
export interface SitePage {
  slug: string;
  locale: string;
  title: string;
  /** Markdown. */
  content: string;
  updated_at: string;
  /** null berarti masih isi bawaan. */
  updated_by: string | null;
  /** null juga kalau auth-service tidak menjawab atau akunnya sudah tidak ada. */
  updated_by_name: string | null;
}

/** Pertanyaan yang dikirim GET /faqs. */
export interface PublicFaq {
  id: string;
  locale: string;
  category: string;
  question: string;
  /** Markdown. */
  answer: string;
  html: string;
  image_url: string | null;
}

export interface AdminFaq extends PublicFaq {
  display_order: number;
  is_active: boolean;
}

export type EmploymentType = "FULL_TIME" | "PART_TIME" | "CONTRACT" | "INTERNSHIP";
export type CareerStatus = "active" | "expired" | "inactive";

/** Lowongan di /careers. Semua isinya teks biasa. */
export interface Career {
  id: string;
  title: string;
  department: string | null;
  location: string | null;
  employment_type: EmploymentType;
  description: string | null;
  /** Satu poin per baris. */
  requirements: string;
  /** https://, http://, atau mailto: */
  apply_url: string | null;
  /** null berarti tanpa batas waktu. */
  expires_at: string | null;
}

export interface AdminCareer extends Career {
  is_active: boolean;
  status: CareerStatus;
}

export interface PublicSitePage extends Pick<SitePage, "slug" | "locale" | "title" | "content" | "updated_at"> {
  html: string;
}

export interface BlogPost {
  id: string;
  title: string;
  slug: string;
  category: BlogCategory;
  /** HTML. */
  content: string;
  cover_url: string;
  status: "DRAFT" | "PUBLISHED";
  published_at: string | null;
  updated_at: string;
}

/** Baris di daftar artikel admin; isinya tidak ikut dikirim. */
export type BlogPostSummary = Omit<BlogPost, "content">;

/** Hasil bacaan OCR KTP; kolom yang tidak terbaca kosong. */
export interface KtpData {
  id_number: string;
  name: string;
  address: string;
  details: KtpDetails;
}

export type KtpDetails = Partial<
  Record<"birth_place" | "birth_date" | "gender" | "rt_rw" | "village" | "district" | "city" | "province" | "marital_status" | "occupation", string>
>;

export type AddonCategory = "music_gear" | "photo_gear" | "food_beverage" | "games_equipment" | "other";
export type AddonType = "rent" | "buy";
export type AddonUnit = "per_item" | "per_hour" | "per_booking";

/** Item katalog milik owner. */
export interface Addon {
  id: string;
  name: string;
  description: string;
  category: AddonCategory;
  addon_type: AddonType;
  pricing_unit: AddonUnit;
  currency: Currency;
  base_price: number;
  /** Jumlah barang; null berarti tanpa batas. Di daftar space, stok yang berlaku di sana. */
  stock_qty?: number | null;
  image_url: string;
  /** Hanya daftar menu: tidak bisa dipesan lewat sistem. */
  pay_at_venue: boolean;
  is_active: boolean;
}

/** Item yang tersedia di satu space, dengan harga yang berlaku di sana. */
export interface SpaceAddon extends Omit<Addon, "base_price" | "is_active"> {
  price: number;
}

export interface AddonLink {
  addon_id: string;
  override_price: number | null;
  stock_qty: number | null;
}

export interface AddonLine {
  addon_id: string;
  name: string;
  quantity: number;
  amount: number;
  unit_price?: number;
}

/** Tagihan tambahan sesudah booking lunas. */
export interface Charge {
  id: string;
  booking_id: string;
  kind: "ADDON" | "RESCHEDULE" | "EXTEND";
  lines: AddonLine[];
  addon_amount: number;
  rent_amount: number;
  tax_amount: number;
  card_fee_amount: number;
  total: number;
  currency: Currency;
  status: "PENDING" | "PAID" | "CANCELLED" | "REFUNDED";
  payment_url?: string;
  served_at: string | null;
  created_at: string;
}

export interface OwnerOrder extends Charge {
  space_title: string;
  start_time: string;
  end_time: string;
  timezone: string;
  invoice_number: string;
}

export interface HourPackage {
  id: string;
  space_id: string;
  room_id: string;
  space_title: string;
  name: string;
  hours: number;
  price: number;
  currency: Currency;
  valid_days: number;
  /** 0 = Minggu. */
  days: number[];
  from_hour: number;
  to_hour: number;
  is_active: boolean;
}

export interface Purchase {
  id: string;
  space_id: string;
  room_id: string;
  space_title: string;
  name: string;
  hours_total: number;
  hours_used: number;
  total: number;
  admin_fee_amount: number;
  tax_amount: number;
  card_fee_amount: number;
  currency: Currency;
  valid_days: number;
  status: "PENDING" | "ACTIVE" | "CLOSED" | "CANCELLED" | "REFUNDED";
  payment_url?: string;
  expires_at: string | null;
  refund_amount: number;
}

export interface TaxTotals {
  currency: Currency;
  collected: number;
  returned: number;
  remitted: number;
}

export interface TaxLedger {
  ppn_enabled: boolean;
  balances: (TaxTotals & { outstanding: number })[];
  periods: (TaxTotals & { period: string })[];
  remittances: { id: string; currency: Currency; period: string; amount: number; paid_on: string; reference: string }[];
}

export interface Waiting {
  id: string;
  space_id: string;
  room_id: string;
  title: string;
  slug: string;
  timezone: string;
  start_time: string;
  hours: number;
  offered_at: string | null;
}

export interface ManagedEvent {
  id: string;
  slug: string;
  organizer_role: string;
  title: string;
  description: string;
  city: string;
  venue: string;
  space_name: string;
  timezone: string;
  start: string;
  end: string;
  status: "PENDING" | "PUBLISHED" | "REJECTED" | "CANCELLED";
  pinned: boolean;
  tickets?: TicketType[];
  sessions?: EventSession[];
  reject_note: string;
  commission_pct: number;
  documents?: { file: string; name: string }[];
}

export interface TicketType {
  id: string;
  name: string;
  price: number;
  quota: number;
  sold: number;
  /** "2027-02-06"; kosong berarti berlaku semua hari. */
  day: string;
  open: boolean;
}

export interface EventSession {
  id: string;
  name: string;
  /** "2027-02-01" */
  day: string;
  /** Jam setempat acara, "09:00". */
  start: string;
  end: string;
  capacity: number;
  sold: number;
  /** Sesinya belum selesai. */
  open: boolean;
}

export interface TicketOrder {
  id: string;
  quantity: number;
  total: number;
  currency: import("./money").Currency;
  status: "PENDING" | "PAID" | "REFUNDED";
  payment_url?: string;
  event_title: string;
  type_name: string;
  /** Kosong untuk event tanpa sesi. */
  session_name?: string;
  session_start?: string;
  session_end?: string;
  slug: string;
  venue: string;
  city: string;
  timezone: string;
  start_time: string;
  end_time: string;
  day: string;
  /** Isi QR, satu per tiket. */
  codes: string[];
}

export interface ScanResult {
  event_title: string;
  type_name: string;
  timezone: string;
  already_scanned: boolean;
  scanned_at: string;
}

export interface TicketRevenue {
  event_title: string;
  currency: import("./money").Currency;
  tickets: number;
  gross_amount: number;
  commission_amount: number;
  organizer_net_amount: number;
}
