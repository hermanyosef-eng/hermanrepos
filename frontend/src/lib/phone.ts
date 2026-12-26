import type { Country } from "./address";

interface PhoneFormat {
  code: string;
  /** Jumlah digit setelah kode negara. */
  min: number;
  max: number;
  example: string;
}

/** Nomor telepon per negara akun. Aturannya sama dengan models/country.go di auth-service. */
export const PHONES: Record<Country, PhoneFormat> = {
  ID: { code: "62", min: 8, max: 13, example: "0812 3456 7890" },
  AU: { code: "61", min: 8, max: 10, example: "0412 345 678" },
  JP: { code: "81", min: 9, max: 11, example: "090 1234 5678" },
};

/** Format internasional tanpa spasi, atau null kalau nomornya bukan milik negara itu. */
export function normalizePhone(country: Country, phone: string): string | null {
  const { code, min, max } = PHONES[country];
  const digits = phone.trim().replace(/[ ()-]/g, "").replace(new RegExp(`^(?:\\+?${code}0?|0)`), `+${code}`);
  return new RegExp(`^\\+${code}\\d{${min},${max}}$`).test(digits) ? digits : null;
}

/** Negara asal nomor yang tersimpan. Nomor lokal (08...) berasal dari akun lama Indonesia. */
export const phoneCountry = (phone: string): Country | undefined =>
  (["ID", "AU", "JP"] as const).find((c) => phone.startsWith(`+${PHONES[c].code}`)) ?? (phone.startsWith("0") ? "ID" : undefined);
