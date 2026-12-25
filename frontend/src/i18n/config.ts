/** Bahasa yang didukung, urut seperti di menu. Teksnya ada di messages/<kode>.json. */
export const LOCALES = [
  { code: "en", label: "EN", name: "English" },
  { code: "id", label: "ID", name: "Bahasa Indonesia" },
  { code: "ja", label: "JA", name: "日本語" },
  { code: "zh", label: "ZH", name: "简体中文" },
  { code: "fr", label: "FR", name: "Français" },
  { code: "de", label: "DE", name: "Deutsch" },
  { code: "ar", label: "AR", name: "العربية" },
] as const;

export type AppLocale = (typeof LOCALES)[number]["code"];

export const DEFAULT_LOCALE: AppLocale = "en";
export const LOCALE_COOKIE = "NEXT_LOCALE";

export const isLocale = (value: unknown): value is AppLocale => LOCALES.some((l) => l.code === value);

export const directionOf = (locale: AppLocale) => (locale === "ar" ? "rtl" : "ltr");
