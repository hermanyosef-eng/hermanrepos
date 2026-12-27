import { cookies } from "next/headers";
import { getRequestConfig } from "next-intl/server";
import en from "../../messages/en.json";
import { getRegionConfig } from "@/lib/region-config";
import { isLocale, LOCALE_COOKIE } from "./config";
import { withEnglish } from "./fallback";

// Bahasa dibaca dari cookie, bukan dari URL, jadi alamat halaman sama untuk semua bahasa. Tanpa cookie memakai APP_DEFAULT_LOCALE.
export default getRequestConfig(async () => {
  const region = await getRegionConfig();
  const saved = (await cookies()).get(LOCALE_COOKIE)?.value;
  const locale = isLocale(saved) ? saved : region.default_locale;
  const { default: texts } = (await import(`../../messages/${locale}.json`)) as { default: object };
  const messages = withEnglish(en, texts);
  return { locale, messages, timeZone: region.countries[0].timezones[0].value };
});
