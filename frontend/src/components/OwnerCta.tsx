"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { canOwnSpaces } from "@/lib/roles";
import { useSession } from "@/lib/useSession";

/** Ajakan menyewakan space di landing page, sesuai status login. */
export function OwnerCta() {
  const t = useTranslations();
  const session = useSession();
  const owner = canOwnSpaces(session?.user);
  const [href, label] = owner
    ? ["/owner/spaces", t("landing.ownerCta")]
    : session
      ? ["/become-spaceowner", t("nav.becomeOwner")]
      : ["/register?intent=spaceowner", t("landing.hostCta")];
  return (
    <section className="relative col-span-2 flex flex-col justify-between gap-6 rounded-[28px] bg-brand p-6 text-on-brand shadow-[0_12px_40px_rgba(0,0,0,0.06)] transition-all duration-300 hover:bg-brand-hover md:col-span-4">
      <div>
        <h2 className="text-lg">{t(owner ? "landing.ownerTitle" : "landing.hostTitle")}</h2>
        <p className="mt-2 max-w-prose">{t(owner ? "landing.ownerBody" : "landing.hostBody")}</p>
      </div>
      {/* Seluruh kartu bisa diklik. Disembunyikan sampai sesi terbaca, supaya space owner tidak sempat melihat ajakan mendaftar. */}
      <Link
        href={href}
        prefetch={session ? undefined : false}
        className={`inline-flex min-h-11 items-center self-start rounded-full bg-on-brand px-5 py-2 font-semibold text-brand transition-all duration-300 after:absolute after:inset-0 after:rounded-[28px] active:scale-[0.98] ${session === undefined ? "invisible" : ""}`}
      >
        {label}
      </Link>
    </section>
  );
}
