import { WifiOff } from "lucide-react";
import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { LogoLockinSpace } from "@/components/LogoLockinSpace";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("pwa");
  return { title: t("offlineTitle"), robots: { index: false } };
}

/** Disimpan service worker dan ditampilkan saat tidak ada koneksi. Tidak memuat data akun apa pun dan jalan tanpa JavaScript. */
export default async function OfflinePage() {
  const t = await getTranslations("pwa");
  return (
    <main className="grid flex-1 place-items-center p-4">
      <section className="glass-panel grid w-full max-w-sm justify-items-center gap-4 p-8 text-center">
        <LogoLockinSpace className="h-12" />
        <WifiOff className="size-10 text-zinc-500 dark:text-zinc-400" strokeWidth={1.5} aria-hidden />
        <h1 className="text-2xl">{t("offlineTitle")}</h1>
        <p className="text-zinc-600 dark:text-zinc-300">{t("offlineBody")}</p>
        {/* Sengaja <a>: saat offline, navigasi penuh lebih pasti daripada router di browser. */}
        {/* eslint-disable-next-line @next/next/no-html-link-for-pages */}
        <a href="/" className="btn">
          {t("retry")}
        </a>
      </section>
    </main>
  );
}
