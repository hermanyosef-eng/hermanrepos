import { cookies } from "next/headers";
import { cache } from "react";
import { getRegionConfig } from "@/lib/region-config";
import { visitorCountry } from "@/lib/visitor";
import { LOCALE_COOKIE } from "./config";
import { pickLocale, pickRegion, REGION_COOKIE, type LanguageRegion, type RegionLocale } from "./regions";

export interface ActiveLanguage {
  region: LanguageRegion;
  locale: RegionLocale;
}

/** Khusus server. Negara: pilihan sendiri, header proxy, lalu negara deployment. Bahasa: cookie kalau tersedia di negara itu, lalu bawaannya. */
export const getActiveLanguage = cache(async (): Promise<ActiveLanguage> => {
  const [jar, detected, deployment] = await Promise.all([cookies(), visitorCountry(), getRegionConfig()]);
  const region = pickRegion(jar.get(REGION_COOKIE)?.value, detected, deployment.country);
  // APP_DEFAULT_LOCALE hanya berlaku untuk negara deployment.
  const configured = region === deployment.country ? deployment.default_locale : null;
  return { region, locale: pickLocale(region, jar.get(LOCALE_COOKIE)?.value, configured) };
});
