import type { Country } from "./address";
import type { CountryConfig, PhoneFormat } from "./region-config";

/** Format internasional tanpa spasi, atau null kalau nomornya bukan milik negara itu. */
export function normalizePhone({ prefix, min_digits, max_digits }: PhoneFormat, phone: string): string | null {
  const code = prefix.slice(1);
  const digits = phone.trim().replace(/[ ()-]/g, "").replace(new RegExp(`^(?:\\+?${code}0?|0)`), prefix);
  return new RegExp(`^\\+${code}\\d{${min_digits},${max_digits}}$`).test(digits) ? digits : null;
}

/** Negara asal nomor yang tersimpan. Nomor lokal (08...) berasal dari akun lama Indonesia. */
export const phoneCountry = (countries: CountryConfig[], phone: string): Country | undefined =>
  countries.find((c) => phone.startsWith(c.phone.prefix) || (c.code === "ID" && phone.startsWith("0")))?.code;

/** Link chat WhatsApp, hanya untuk nomor ponsel di negara yang dilayani; telepon kantor biasanya tidak punya WhatsApp. */
export const whatsappLink = (phone: string): string | null =>
  /^\+(?:628|614|81[789]0)\d+$/.test(phone) ? `https://wa.me/${phone.slice(1)}` : null;
