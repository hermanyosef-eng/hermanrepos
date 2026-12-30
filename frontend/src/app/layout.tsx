import type { Metadata, Viewport } from "next";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getMessages, getTranslations } from "next-intl/server";
import { headers } from "next/headers";
import { Alexandria, Plus_Jakarta_Sans } from "next/font/google";
import type { ReactNode } from "react";
import { ActiveLanguageProvider } from "@/components/ActiveLanguage";
import { CookieConsentBanner } from "@/components/CookieConsentBanner";
import { MobileRoute } from "@/components/MobileRoute";
import { ServiceWorker } from "@/components/ServiceWorker";
import { PinDialog } from "@/components/PinDialog";
import { SingleDevice } from "@/components/SingleDevice";
import { Providers } from "@/components/Providers";
import { RegionConfigProvider } from "@/components/RegionConfig";
import { getActiveLanguage } from "@/i18n/active";
import { directionOf } from "@/i18n/config";
import { getRegionConfig } from "@/lib/region-config";
import "./globals.css";

const body = Plus_Jakarta_Sans({ subsets: ["latin"], variable: "--font-jakarta" });
// Huruf Arab tidak ada di Plus Jakarta Sans. Hanya diunduh saat halamannya berbahasa Arab.
const arabic = Alexandria({ subsets: ["arabic"], variable: "--font-arabic", preload: false });

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("meta");
  return {
    title: { default: t("home"), template: "%s | LockinSpace" },
    description: t("homeDescription"),
    applicationName: "LockinSpace",
    appleWebApp: { capable: true, title: "LockinSpace", statusBarStyle: "default" },
  };
}

// viewportFit cover: halaman mengisi layar berponi, lalu jaraknya diatur dengan env(safe-area-inset-*). Zoom tidak dikunci.
export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  viewportFit: "cover",
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#F6F6F9" },
    { media: "(prefers-color-scheme: dark)", color: "#09090B" },
  ],
};

export default async function RootLayout({ children }: { children: ReactNode }) {
  const locale = await getLocale();
  const messages = await getMessages();
  return (
    // next-themes mengubah class <html> sebelum hydration.
    <html lang={locale} dir={directionOf(locale)} suppressHydrationWarning className={`${body.variable} ${arabic.variable}`}>
      <body className="ios-canvas flex min-h-screen flex-col">
        <NextIntlClientProvider messages={messages}>
          <Providers nonce={(await headers()).get("x-nonce") ?? undefined}>
            <RegionConfigProvider config={await getRegionConfig()}>
              <ActiveLanguageProvider value={await getActiveLanguage()}>{children}</ActiveLanguageProvider>
            </RegionConfigProvider>
            <CookieConsentBanner />
            <SingleDevice />
            <PinDialog />
            <MobileRoute />
            <ServiceWorker />
          </Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
