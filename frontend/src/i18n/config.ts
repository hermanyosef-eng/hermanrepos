/** Bahasa yang teksnya ada di messages/<kode>.json, dan bahasa konten di admin. Pilihan pengunjung per negara ada di regions.ts. */
export const LOCALES = [
  { code: "en", label: "EN", name: "English" },
  { code: "id", label: "ID", name: "Bahasa Indonesia" },
  { code: "ms", label: "MS", name: "Bahasa Melayu" },
  { code: "ja", label: "JA", name: "日本語" },
  { code: "zh", label: "ZH", name: "简体中文" },
  { code: "zh-TW", label: "繁", name: "繁體中文" },
  { code: "fr", label: "FR", name: "Français" },
  { code: "de", label: "DE", name: "Deutsch" },
  { code: "ar", label: "AR", name: "العربية" },
] as const;

export type AppLocale = (typeof LOCALES)[number]["code"];

export const LOCALE_COOKIE = "NEXT_LOCALE";

export const isLocale = (value: unknown): value is AppLocale => LOCALES.some((l) => l.code === value);

export const directionOf = (locale: AppLocale) => (locale === "ar" ? "rtl" : "ltr");
