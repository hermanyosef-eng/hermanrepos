"use client";

import Link from "next/link";
import { usePathname, useSearchParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { useSession } from "@/lib/useSession";
import { BecomeOwnerButton } from "./BecomeOwner";

/** guest = belum login, owner = sudah login tetapi belum mengaktifkan mode space owner. */
export function ForbiddenState({ reason }: { reason: "guest" | "owner" }) {
  const t = useTranslations("forbidden");
  const session = useSession();
  const pathname = usePathname();
  const query = useSearchParams().toString();
  const here = query ? `${pathname}?${query}` : pathname;
  // Aktivasi butuh token di browser. Kalau sesinya hilang di sini, user perlu masuk lagi.
  const guest = reason === "guest" || session === null;
  return (
    <div className="glass-panel mx-auto mt-6 grid max-w-xl justify-items-center gap-3 px-6 py-14 text-center sm:px-12">
      <p className="text-8xl font-semibold tracking-[-0.04em] text-brand tabular-nums sm:text-9xl" aria-hidden>
        403
      </p>
      <h1>{t(guest ? "guestTitle" : "ownerTitle")}</h1>
      <p className="mb-4 text-pretty text-zinc-600 dark:text-zinc-300">{t(guest ? "guestBody" : "ownerBody")}</p>
      <div className="flex flex-wrap justify-center gap-3">
        {guest ? (
          <Link href={`/login?next=${encodeURIComponent(here)}`} prefetch={false} className="btn">
            {t("login")}
          </Link>
        ) : (
          // Dimuat ulang supaya server memeriksa token baru dan membuka halaman yang tadi dituju.
          session && <BecomeOwnerButton token={session.access_token} onDone={() => window.location.reload()} />
        )}
        <Link href="/" className="btn-quiet px-6">
          {t("home")}
        </Link>
      </div>
    </div>
  );
}
