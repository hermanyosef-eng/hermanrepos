import type { AppLocale } from "./config";

/**
 * Bahasa di menu. texts adalah file messages/ yang dipakai: bahasa tanpa file sendiri tampil dalam bahasa Inggris.
 * Kalau terjemahannya sudah siap, cukup ganti texts-nya.
 */
export const REGION_LANGUAGES = {
  id: { label: "ID", name: "Bahasa Indonesia", texts: "id" },
  en: { label: "EN", name: "English", texts: "en" },
  ms: { label: "MS", name: "Bahasa Melayu", texts: "ms" },
  ja: { label: "JA", name: "日本語", texts: "ja" },
  "zh-CN": { label: "简", name: "简体中文", texts: "zh" },
  "zh-TW": { label: "繁", name: "繁體中文", texts: "zh-TW" },
} as const satisfies Record<string, { label: string; name: string; texts: AppLocale }>;

export type RegionLocale = keyof typeof REGION_LANGUAGES;

/** Bahasa yang ditawarkan di tiap negara, urut seperti di menu. */
export const REGION_LOCALES = {
  ID: { locales: ["id", "en"], default: "id" },
  JP: { locales: ["ja", "en"], default: "ja" },
  AU: { locales: ["en", "zh-CN", "zh-TW"], default: "en" },
  SG: { locales: ["en", "ms", "zh-CN", "zh-TW", "id"], default: "en" },
  MY: { locales: ["ms", "en", "zh-CN", "zh-TW"], default: "ms" },
} as const satisfies Record<string, { locales: readonly RegionLocale[]; default: RegionLocale }>;

export type LanguageRegion = keyof typeof REGION_LOCALES;

export const DEFAULT_LANGUAGE_REGION: LanguageRegion = "ID";

/** Negara yang dipilih sendiri. Hanya mengatur pilihan bahasa; space yang tampil tetap mengikuti Geo-IP. */
export const REGION_COOKIE = "NEXT_REGION";

const toRegion = (code?: string | null): LanguageRegion | undefined => {
  const upper = code?.trim().toUpperCase() ?? "";
  return Object.hasOwn(REGION_LOCALES, upper) ? (upper as LanguageRegion) : undefined;
};

/** Negara pertama yang punya daftar bahasa, dari yang paling diutamakan. */
export function pickRegion(...codes: (string | null | undefined)[]): LanguageRegion {
  for (const code of codes) {
    const region = toRegion(code);
    if (region) return region;
  }
  return DEFAULT_LANGUAGE_REGION;
}

export const getAvailableLocales = (region?: string | null): readonly RegionLocale[] => REGION_LOCALES[pickRegion(region)].locales;

/** Bahasa pertama dari saved yang ditawarkan di negara ini, atau bahasa bawaan negaranya. */
export function pickLocale(region: LanguageRegion, ...saved: (string | null | undefined)[]): RegionLocale {
  const available = getAvailableLocales(region);
  for (const code of saved) {
    const wanted = code === "zh" ? "zh-CN" : code; // Cookie lama dan APP_DEFAULT_LOCALE menulis zh.
    const found = available.find((l) => l === wanted);
    if (found) return found;
  }
  return REGION_LOCALES[region].default;
}
