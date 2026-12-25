"use client";

import { useRouter } from "next/navigation";
import { startTransition } from "react";
import { useTranslations } from "next-intl";
import { SiteChrome } from "@/components/SiteChrome";

/** Tampil saat halaman tidak bisa dirender, misalnya karena API atau pemeriksaan sesi sedang mati. */
export default function ErrorPage({ reset }: { reset: () => void }) {
  const t = useTranslations();
  const router = useRouter();
  return (
    <SiteChrome>
      <div className="py-12">
        <h1>{t("pages.unavailable")}</h1>
        <p className="mt-3 mb-6">{t("errors.UPSTREAM_UNAVAILABLE")}</p>
        <button
          type="button"
          className="btn"
          onClick={() =>
            startTransition(() => {
              router.refresh();
              reset();
            })
          }
        >
          {t("pages.retry")}
        </button>
      </div>
    </SiteChrome>
  );
}
