import { cookies } from "next/headers";
import { getRequestConfig } from "next-intl/server";
import type en from "../../messages/en.json";
import { DEFAULT_LOCALE, isLocale, LOCALE_COOKIE } from "./config";

// Bahasa dibaca dari cookie, bukan dari URL, jadi alamat halaman sama untuk semua bahasa.
export default getRequestConfig(async () => {
  const saved = (await cookies()).get(LOCALE_COOKIE)?.value;
  const locale = isLocale(saved) ? saved : DEFAULT_LOCALE;
  const { default: messages } = (await import(`../../messages/${locale}.json`)) as { default: typeof en };
  return { locale, messages, timeZone: "Asia/Jakarta" };
});
