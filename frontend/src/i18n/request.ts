import { getRequestConfig } from "next-intl/server";
import en from "../../messages/en.json";
import { getRegionConfig } from "@/lib/region-config";
import { getActiveLanguage } from "./active";
import { withEnglish } from "./fallback";
import { REGION_LANGUAGES } from "./regions";

// Bahasa dibaca dari cookie, bukan dari URL, jadi alamat halaman sama untuk semua bahasa.
export default getRequestConfig(async () => {
  const [region, active] = await Promise.all([getRegionConfig(), getActiveLanguage()]);
  const locale = REGION_LANGUAGES[active.locale].texts;
  const { default: texts } = (await import(`../../messages/${locale}.json`)) as { default: object };
  const messages = withEnglish(en, texts);
  return { locale, messages, timeZone: region.countries[0].timezones[0].value };
});
