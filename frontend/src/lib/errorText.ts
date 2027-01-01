import { useLocale, useMessages, useTranslations } from "next-intl";
import type en from "../../messages/en.json";
import type { ApiError } from "./api";

type RuleKey = keyof typeof en.rules;
type ErrorKey = keyof typeof en.errors;

/**
 * Kalimat aturan dari backend ({a} dan {b} adalah angka atau daftar kode negara) dan kunci terjemahannya di "rules".
 * tests/i18n.test.tsx mencocokkannya dengan teks di services/, jadi kalimat yang berubah di Go ketahuan di sana.
 */
export const BACKEND_RULES: Record<RuleKey, string> = {
  communityName: "Nama komunitas 3 sampai 80 karakter, tanpa link",
  communityDescription: "Deskripsi komunitas 20 sampai 2000 karakter",
  communityCity: "Kota komunitas wajib diisi",
  communityCategory: "Kategori komunitas tidak dikenal",
  communityPlatform: "Platform grup tidak dikenal",
  communityLink: "Link grup harus https dan sesuai platformnya",
  communityReason: "Alasan penolakan 3 sampai 500 karakter",
  orderClosed: "Pesanan hanya bisa dibuat untuk booking lunas, paling lambat 30 menit sebelum sesi berakhir",
  chargeMethod: "Booking yang dibayar dengan kartu hanya bisa ditambah dengan kartu, dan sebaliknya",
  addonName: "Nama item harus 2 sampai 120 karakter",
  addonDescription: "Deskripsi item maksimal 500 karakter",
  addonChoice: "Pilihan item tidak dikenal",
  addonPrice: "Harga item tidak valid",
  priceRules: "Aturan harga tidak valid",
  packageInvalid: "Paket jam tidak valid",
  packageCombine: "Jam paket tidak digabung dengan voucher atau item tambahan",
  extendHours: "Jumlah jam tambahan tidak valid",
  taxRemittance: "Data setoran pajak tidak valid",
  waitlistFree: "Jam ini masih kosong, langsung booking saja",
  waitlistInvalid: "Jadwal antrean tidak valid",
  eventTitle: "Judul event 5 sampai 120 karakter",
  eventDescription: "Deskripsi event 20 sampai 5000 karakter",
  eventPlace: "Kota dan alamat event wajib diisi",
  eventSchedule: "Jadwal event tidak valid",
  eventVideo: "Link video harus dari YouTube",
  eventImage: "Foto event harus hasil upload",
  eventReason: "Alasan penolakan wajib diisi",
  ticketData: "Data tiket tidak valid",
  ticketSales: "Periode penjualan tiket tidak valid",
  ticketQuantity: "Jumlah tiket tidak valid",
  eventDocuments: "Lampirkan 1 sampai 10 dokumen pendukung PDF, JPG, atau PNG, maksimal 5 MB per file",
  eventCommission: "Bagi hasil harus 0 sampai 100 persen",
  eventCancel: "Alasan pembatalan wajib diisi",
  calendarUrl: "Alamat kalender tidak valid",
  calendarFetch: "Kalender tidak bisa diambil atau bukan file iCal",
  waitlistOwn: "Jam ini sudah kamu booking",
  waitlistLimit: "Antrean jadwal paling banyak 10",
  addonQuantity: "Jumlah barang tidak valid",
  addonLinks: "Daftar item space tidak valid",
  addonFreeSpace: "Item gratis hanya untuk voucher satu space",
  addonFreeMissing: "Item gratis tidak ditawarkan di space ini",
  roomClosed: "Ruangan tidak menerima booking pada tanggal itu",
  roomStatusUnknown: "Status ruangan tidak dikenal",
  roomStatusNote: "Catatan status maksimal 300 karakter, tanpa nomor atau alamat kontak",
  roomStatusDate: "Tanggal status harus berformat YYYY-MM-DD",
  roomStatusRange: "Tanggal selesai tidak boleh sebelum tanggal mulai",
  accessNoteLong: "Catatan akses maksimal 500 karakter",
  billingName: "Nama perusahaan wajib diisi",
  billingLength: "Nama maksimal 150 karakter dan alamat 300 karakter",
  billingTaxId: "Nomor pajak (NPWP) tidak valid",
  billingClosed: "Data perusahaan hanya bisa diisi setelah lunas sampai 7 hari setelah sesi",
  voucherDays: "Hari berlaku tidak dikenal",
  voucherHours: "Jam berlaku harus diisi dari dan sampai, dengan jam selesai setelah jam mulai",
  voucherWindows: "Jadwal voucher maksimal 14 baris",
  voucherMinHours: "Minimal durasi voucher harus 0 sampai 72 jam",
  voucherRooms: "Room harus berada di space yang dipilih",
  voucherText: "Deskripsi serta syarat dan ketentuan maksimal 1000 karakter",
  voucherImage: "Alamat gambar tidak valid",
  voucherPublicLimit: "Voucher platform yang publik wajib punya kuota dan tanggal berakhir",
  voucherContact: "Nomor telepon, email, dan link chat tidak boleh ada di voucher",
  coAdminLimit: "Co-admin tidak bisa mengelola akun admin lain. Minta superadmin melakukannya.",
  payoutStatus: "Status harus PROCESSING, PAID, atau REJECTED",
  payoutNoteLength: "Catatan maksimal 500 karakter",
  payoutNoteRequired: "Tulis alasan penolakan di catatan",
  notYourTurn: "Permintaan ini menunggu jawaban pihak lain",
  nameLength: "Nama harus 2 sampai 100 karakter",
  usernameFormat: "Username harus 3 sampai 30 karakter: huruf, angka, titik, atau garis bawah",
  emailFormat: "Format email tidak valid",
  phoneLength: "Nomor telepon harus 7 sampai 20 karakter, contoh 0812 3456 7890",
  contactText: "Judul, deskripsi, dan nama host tidak boleh berisi nomor telepon, email, atau link chat. Isi nomornya di kolom kontak",
  contactPhone: "Nomor kontak harus diawali 0 atau kode negara, contoh +62 812 3456 7890",
  locationLength: "Lokasi maksimal 120 karakter",
  passwordLength: "Password harus 8 sampai 72 karakter",
  newPasswordLength: "Password baru harus 8 sampai 72 karakter",
  subjectLength: "Subjek harus 5 sampai 120 karakter",
  messageLength: "Pesan harus 1 sampai 2000 karakter",
  reviewRating: "Rating harus 1 sampai 5",
  reviewLength: "Ulasan harus 1 sampai 2.000 karakter",
  reviewPhotos: "Foto ulasan maksimal 3",
  reviewReply: "Balasan harus 1 sampai 1.000 karakter",
  reasonLength: "Alasan harus 5 sampai 500 karakter",
  bookingFinal: "Booking sudah final",
  startFuture: "Waktu mulai harus di masa depan",
  endAfterStart: "Waktu selesai harus setelah waktu mulai",
  wholeHours: "Durasi harus dalam jam bulat",
  maxDuration: "Durasi maksimal {a} jam per booking",
  minDuration: "Durasi minimal di space ini {a} jam",
  stepDuration: "Durasi di space ini bertambah per {a} jam, mulai dari {b} jam",
  outsideHours: "Jam ini di luar jam operasional",
  startSlot: "Jam mulai harus sesuai slot yang tersedia",
  spaceTitleLength: "Judul harus 3 sampai 100 karakter",
  postTitleLength: "Judul harus 3 sampai 150 karakter",
  description: "Deskripsi wajib diisi",
  category: "Kategori wajib dipilih",
  categoryName: "Nama kategori harus 2 sampai 100 karakter",
  categoryIcon: "Ikon kategori tidak dikenal",
  categorySlug: "Slug kategori hanya boleh huruf kecil, angka, dan tanda hubung, maksimal 64 karakter",
  area: "Luas ruangan (m²) harus lebih dari 0",
  capacity: "Kapasitas harus 1 sampai 100.000 orang",
  price: "Harga per jam harus lebih dari 0 dan maksimal 1 miliar",
  minDurationRange: "Durasi minimal harus 1 sampai 24 jam",
  stepRange: "Kelipatan durasi harus 1 sampai 24 jam",
  bufferRange: "Jeda antar booking harus 0 sampai 240 menit",
  city: "Kota wajib diisi",
  address: "Alamat wajib diisi",
  province: "Provinsi, state, atau prefecture wajib diisi",
  subdistrict: "Kecamatan wajib diisi",
  postalCode: "Kode pos harus {a} digit",
  closeAfterOpen: "Jam tutup harus setelah jam buka, format HH:MM, paling akhir 24:00",
  noLongDay: "Tidak ada hari yang buka cukup lama untuk durasi minimal {a} jam",
  bothCoordinates: "Latitude dan longitude harus diisi keduanya",
  coordinateRange: "Latitude harus -90 sampai 90 dan longitude -180 sampai 180",
  mapsLink: "Tautan harus dari Google Maps, misalnya https://maps.app.goo.gl/...",
  minVideos: "Minimal {a} video ruangan, baru ada {b}",
  minImages: "Minimal {a} foto ruangan, baru ada {b}",
  maxMedia: "Maksimal {a} media",
  slugFormat: "Slug hanya boleh huruf kecil, angka, dan tanda hubung, maksimal 100 karakter",
  postContent: "Isi artikel wajib diisi",
  coverUrl: "URL gambar sampul tidak valid",
  bannerTitle: "Judul banner harus 1 sampai 160 karakter",
  careerTitle: "Judul lowongan harus 2 sampai 150 karakter",
  careerDepartment: "Departemen maksimal 80 karakter",
  careerLocation: "Lokasi lowongan maksimal 100 karakter",
  careerType: "Tipe pekerjaan harus FULL_TIME, PART_TIME, CONTRACT, atau INTERNSHIP",
  careerDescription: "Deskripsi lowongan maksimal 10.000 karakter",
  careerRequirements: "Requirements wajib diisi, maksimal 10.000 karakter",
  careerLink: "Link lamar harus diawali https:// atau http://, atau berupa alamat email",
  bannerLink: "Link harus diawali https://, http://, atau /",
  alias: "Nama alias harus 2 sampai 80 karakter",
  hostAlias: "Nama host harus 2 sampai 100 karakter",
  aliasMarkup: "Nama alias tidak boleh berisi tanda < atau >",
  aliasReserved: "Nama alias tidak boleh memakai nama LockinSpace",
  locationRequired: "Lokasi wajib diisi",
  phoneCountry: "Nomor telepon harus diawali +{a} sesuai negara akun",
  accountCountry: "Negara akun harus {a}",
  spaceCountry: "Negara harus {a}",
  documentAccountCountry: "Negara dokumen harus sama dengan negara akun",
  countryFixed: "Negara akun tidak bisa diganti lagi. Buat akun baru untuk negara lain",
  roomName: "Nama room harus 2 sampai 120 karakter",
  phoneRequired: "Nomor telepon wajib diisi",
  pageTitleLength: "Judul harus 1 sampai 200 karakter",
  nik: "NIK harus 16 digit angka",
  addressLength: "Alamat maksimal 500 karakter",
  birthDate: "Tanggal lahir tidak valid",
  gender: "Jenis kelamin tidak valid",
  ktpDetail: "Isian data KTP maksimal 100 karakter",
  mykadNumber: "Nomor MyKad harus 12 digit angka",
  nricNumber: "Nomor NRIC atau FIN harus 9 huruf atau angka",
  documentCountry: "Negara dokumen harus {a}",
  documentType: "Jenis dokumen ini tidak diterima untuk negara yang dipilih",
  passportNumber: "Nomor paspor harus 6 sampai 9 huruf atau angka",
  auNumber: "Nomor dokumen harus 6 sampai 12 huruf atau angka",
  jpNumber: "Nomor dokumen harus 12 digit angka",
  residenceNumber: "Nomor kartu residen harus 12 huruf atau angka",
  documentPhoto: "Foto dokumen identitas wajib diupload",
  selfiePhoto: "Selfie bersama dokumen identitas wajib diupload",
  anglePhotos: "Foto 360° wajib lengkap: depan, kiri, dan kanan",
  accountDigits: "Nomor rekening bank ini harus {a} digit",
  accountLength: "Nomor rekening harus {a} sampai {b} digit",
  accountNotFound: "Rekening tidak ditemukan atau tidak aktif di bank ini",
  accountOnlyDigits: "Nomor rekening hanya boleh berisi angka",
  faqQuestion: "Pertanyaan harus 1 sampai 300 karakter",
  faqAnswer: "Jawaban wajib diisi, maksimal 20.000 karakter",
  faqSearch: "Kata kunci maksimal 100 karakter",
  pageContent: "Isi halaman wajib diisi, maksimal 100.000 karakter",
  currencyServed: "Mata uang ini tidak dilayani di sini",
  voucherCode: "Kode voucher harus 3 sampai 32 karakter: huruf, angka, strip, atau garis bawah",
  voucherName: "Nama voucher wajib diisi, maksimal 120 karakter",
  voucherPercent: "Diskon harus lebih dari 0 dan paling besar 100 persen",
  voucherMax: "Batas diskon harus lebih dari 0",
  voucherMin: "Minimum transaksi tidak boleh negatif",
  voucherQuota: "Kuota harus lebih dari 0",
  voucherPeriod: "Waktu berakhir harus setelah waktu mulai",
  voucherSpace: "Space ini tidak ada di akunmu",
  tierRows: "Tier harus 1 sampai 10 baris dan dimulai dari pendapatan 0",
  tierOrder: "Pendapatan minimum tiap tier harus lebih besar dari tier sebelumnya",
  rescheduleRange: "Batas reschedule harus 1 sampai 60 hari sebelum jadwal",
  freeCancelRange: "Batas bebas denda harus 0 sampai 60 hari sebelum jadwal",
  penaltyRange: "Denda pembatalan harus 0 sampai 100 persen",
  staffPin: "PIN harus 6 digit angka",
  staffPinWeak: "PIN ini mudah ditebak. Jangan pakai angka yang sama semua atau berurutan",
  sameSchedule: "Pilih jadwal yang berbeda dari jadwal sekarang",
  tierRate: "Komisi harus antara 10 dan 25 persen dan tidak boleh naik di tier berikutnya",
  complaintReason: "Jelaskan masalahnya dalam 10 sampai 1000 karakter",
  complaintEvidence: "Sertakan 1 sampai 5 foto dan 1 video sebagai bukti",
  complaintAmount: "Nominal harus lebih dari 0 dan tidak melebihi nilai sewa",
  complaintFiles: "Foto harus JPG, PNG, atau WebP maksimal 5 MB; video MP4 atau WebM maksimal 50 MB",
  complaintNote: "Catatan maksimal 1000 karakter",
  complaintNoteRequired: "Tulis alasan keputusan di catatan",
  talentCategories: "Pilih 1 sampai 3 kategori",
  talentCities: "Isi 1 sampai 5 kota jangkauan",
  talentPrice: "Harga harus lebih dari 0",
  talentDuration: "Durasi harus 1 sampai 72 jam",
  talentLink: "Link portofolio harus alamat https Instagram atau YouTube",
  talentDate: "Tanggal job tidak boleh sebelum hari ini",
  talentRating: "Rating harus 1 sampai 5",
};

const PATTERNS = (Object.entries(BACKEND_RULES) as [RuleKey, string][]).map(([key, text]) => ({
  key,
  pattern: new RegExp(`^${text.replace(/[.*+?^$()|[\]\\]/g, "\\$&").replace(/\{[ab]\}/g, "(\\d+|[A-Z]{2}(?:, [A-Z]{2})*)")}$`),
}));

export function matchRule(text: string): { key: RuleKey; values: { a: string; b: string } } | null {
  for (const { key, pattern } of PATTERNS) {
    const m = pattern.exec(text);
    if (m) return { key, values: { a: m[1] ?? "", b: m[2] ?? "" } };
  }
  return null;
}

/** "ID, AU" menjadi "Indonesia atau Australia"; angka tidak berubah. */
function countryNames(value: string, locale: string): string {
  if (!/^[A-Z]/.test(value)) return value;
  const names = new Intl.DisplayNames([locale], { type: "region" });
  return new Intl.ListFormat(locale, { type: "disjunction" }).format(value.split(", ").map((c) => names.of(c) ?? c));
}

const MALFORMED = ["INVALID_JSON", "INVALID_BODY", "INVALID_QUERY"];

/** Pesan error dalam bahasa yang dipilih. Yang tidak dikenal tampil seperti dikirim backend. */
export function useErrorText() {
  const rules = useTranslations("rules");
  const errors = useTranslations("errors");
  const known = useMessages().errors;
  const locale = useLocale();
  const line = (text: string) => {
    const rule = matchRule(text);
    return rule && rules(rule.key, { a: countryNames(rule.values.a, locale), b: rule.values.b });
  };
  return {
    message: (error: ApiError) => {
      const rule = line(error.message);
      if (rule) return rule;
      const code = MALFORMED.includes(error.code) ? "INVALID_REQUEST" : error.code;
      return code in known ? errors(code as ErrorKey) : error.message;
    },
    detail: (text: string) => line(text) ?? text,
  };
}
