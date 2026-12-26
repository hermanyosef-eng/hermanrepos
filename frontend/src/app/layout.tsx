import type { Metadata } from "next";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getMessages, getTranslations } from "next-intl/server";
import { headers } from "next/headers";
import { Alexandria, Plus_Jakarta_Sans } from "next/font/google";
import type { ReactNode } from "react";
import { CookieConsentBanner } from "@/components/CookieConsentBanner";
import { Providers } from "@/components/Providers";
import { RegionConfigProvider } from "@/components/RegionConfig";
import { directionOf } from "@/i18n/config";
import { getRegionConfig } from "@/lib/region-config";
import "./globals.css";

const body = Plus_Jakarta_Sans({ subsets: ["latin"], variable: "--font-jakarta" });
// Huruf Arab tidak ada di Plus Jakarta Sans. Hanya diunduh saat halamannya berbahasa Arab.
const arabic = Alexandria({ subsets: ["arabic"], variable: "--font-arabic", preload: false });

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("meta");
  return { title: { default: t("home"), template: "%s | LockinSpace" }, description: t("homeDescription") };
}

export default async function RootLayout({ children }: { children: ReactNode }) {
  const locale = await getLocale();
  // Isi halaman info dan artikel bawaan dirender di server, jadi tidak ikut dikirim ke browser.
  const { info: _info, posts: _posts, ...messages } = await getMessages();
  return (
    // next-themes mengubah class <html> sebelum hydration.
    <html lang={locale} dir={directionOf(locale)} suppressHydrationWarning className={`${body.variable} ${arabic.variable}`}>
      <body className="ios-canvas flex min-h-screen flex-col">
        <NextIntlClientProvider messages={messages}>
          <Providers nonce={(await headers()).get("x-nonce") ?? undefined}>
            <RegionConfigProvider config={await getRegionConfig()}>{children}</RegionConfigProvider>
            <CookieConsentBanner />
          </Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
