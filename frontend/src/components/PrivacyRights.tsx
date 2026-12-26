"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { DELETE_ACCOUNT_ID } from "@/lib/deleteAccount";
import { saveConsent } from "@/lib/cookieConsent";
import { isAdmin } from "@/lib/roles";
import { useSession } from "@/lib/useSession";

/** Bagian tetap di /info/privacy. Terpisah dari isi halaman, jadi tidak hilang saat admin mengedit teksnya. */
export function PrivacyRights() {
  const t = useTranslations("privacyRights");
  const session = useSession();
  return (
    <section className="glass-panel mt-6 grid gap-4 p-6 sm:p-8">
      <h2 className="text-2xl">{t("title")}</h2>
      <p>{t("intro")}</p>
      <ul className="grid list-disc gap-2 ps-6">
        <li>{t("access")}</li>
        <li>{t("erase")}</li>
        <li>{t("kept")}</li>
        <li>{t("conditions")}</li>
      </ul>
      <div className="flex flex-wrap gap-3">
        {!isAdmin(session?.user.role) && (
          <Link href={`/profile#${DELETE_ACCOUNT_ID}`} className="btn">
            {t("open")}
          </Link>
        )}
        <button type="button" className="btn-quiet px-6" onClick={() => saveConsent(null)}>
          {t("cookies")}
        </button>
      </div>
    </section>
  );
}
