import type { AppLocale } from "@/i18n/config";
import { api } from "./api";
import type { Country } from "./address";
import type { Currency } from "./money";
import fallback from "./region-default.json";
import type { DocumentType } from "./types";

/** Isi GET /config/public: aturan wilayah deployment ini, dari internal/config/region.go. */
export interface RegionConfig {
  country: Country;
  currency: Currency;
  phone_prefix: string;
  default_locale: AppLocale;
  deployment_mode: "regional" | "global";
  /** Jalur kode verifikasi nomor telepon; kosong kalau belum tersedia. */
  phone_otp_channel: "whatsapp" | "sms" | "";
  /** Negara yang dilayani, mulai dari negara deployment. Di mode regional hanya satu. */
  countries: CountryConfig[];
}

export interface CountryConfig {
  code: Country;
  currency: Currency;
  phone: PhoneFormat;
  address: { fields: AddressField[] };
  /** Yang pertama menjadi pilihan awal. */
  kyc_documents: IdentityDocument[];
  timezones: { value: string; label: string }[];
  bank_account: { min_digits: number; max_digits: number };
  /** Biaya admin per booking yang dibayar customer. */
  customer_admin_fee: number;
  /** Pecahan, misalnya 0.11. */
  tax_rate: number;
}

export interface PhoneFormat {
  prefix: string;
  /** Jumlah digit setelah kode negara. */
  min_digits: number;
  max_digits: number;
  example: string;
}

export interface AddressField {
  name: "province_state" | "regency_district" | "subdistrict" | "address" | "postal_code" | "po_box";
  required: boolean;
  max_length: number;
  pattern?: string;
  example?: string;
  /** Pilihan tetap, misalnya state di Australia, dengan zona waktunya. */
  options?: { value: string; timezone: string }[];
}

export interface IdentityDocument {
  type: DocumentType;
  min: number;
  max: number;
  digits: boolean;
  example: string;
}

/** Dipakai hanya sebelum backend pernah menjawab. Isinya dijaga tetap sama dengan backend oleh TestConfigPublic. */
export const DEFAULT_REGION = fallback as RegionConfig;

/** Aturan satu negara. Akun lama dari negara yang tidak lagi dilayani memakai aturan negara deployment. */
export const countryConfig = (region: RegionConfig, code?: string | null): CountryConfig =>
  region.countries.find((c) => c.code === code) ?? region.countries[0];

const TTL = 60_000;
let last: RegionConfig | null = null;
let expires = 0;
let pending: Promise<RegionConfig> | null = null;

/** Khusus server. Diambil paling sering sekali semenit; kalau backend mati, jawaban terakhir tetap dipakai. */
export async function getRegionConfig(): Promise<RegionConfig> {
  if (last && Date.now() < expires) return last;
  pending ??= api<RegionConfig>("/config/public", { signal: AbortSignal.timeout(3000) })
    .then((config) => {
      last = config;
      expires = Date.now() + TTL;
      return config;
    })
    .catch((err: unknown) => {
      console.warn("Konfigurasi wilayah tidak bisa dimuat:", err instanceof Error ? err.message : err);
      return last ?? DEFAULT_REGION;
    })
    .finally(() => {
      pending = null;
    });
  return pending;
}
