"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { usePath } from "@/lib/usePath";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { DashboardShell } from "@/components/DashboardShell";
import { Toast } from "@/components/Toast";
import { api } from "@/lib/api";
import { ownerNavFor, ownerNavId } from "@/lib/ownerNav";
import { CAPABILITIES, capabilities, HOSTING_HOME } from "@/lib/roles";
import type { CancellationDetail } from "@/lib/types";
import { useSession } from "@/lib/useSession";

interface Owner {
  /** Dashboard sudah memuat daftar pembatalan, jadi jumlah yang perlu dijawab dikirim ke sidebar. */
  setWaiting: (list: CancellationDetail[]) => void;
  /** Pesan sukses yang tetap tampil setelah pindah halaman di dalam /owner. */
  toast: (message: string) => void;
}

const OwnerContext = createContext<Owner>({ setWaiting: () => undefined, toast: () => undefined });
export const useOwner = () => useContext(OwnerContext);

/** Kerangka semua halaman space owner. */
export function OwnerShell({ children }: { children: ReactNode }) {
  const t = useTranslations();
  const session = useSession();
  const pathname = usePath();
  const current = ownerNavId(pathname, useSearchParams());
  const [waiting, setWaiting] = useState(0);
  const [message, setMessage] = useState<string | null>(null);
  const [owner] = useState<Owner>(() => ({
    setWaiting: (list) => setWaiting(list.filter((c) => c.status === "PENDING_OWNER").length),
    toast: setMessage,
  }));

  const caps = capabilities(session?.user);
  const allowed = caps.length > 0;
  const loads = caps.includes("spaces") && !pathname.startsWith("/owner/dashboard");
  useEffect(() => {
    if (!loads) return;
    api<CancellationDetail[]>("/owner/cancellations")
      .then(owner.setWaiting)
      .catch(() => undefined); // Angka di menu hanya pelengkap; dashboard menampilkan error-nya sendiri.
  }, [loads, pathname, owner]);

  if (session === undefined) return null;
  // Hanya terjadi kalau sesinya berakhir saat halaman ini terbuka; selain itu server sudah membalas 403.
  if (!allowed) {
    return (
      <main className="mx-auto grid w-full max-w-6xl flex-1 content-start justify-items-start gap-4 p-6">
        <h1>{t("owner.title")}</h1>
        <Link href={`/auth?next=${pathname}`} className="btn">
          {t("owner.signIn")}
        </Link>
      </main>
    );
  }

  const title =
    pathname === "/owner/spaces/new"
      ? t("meta.ownerSpaceNew")
      : pathname.endsWith("/edit")
        ? t("meta.ownerSpaceEdit")
        : pathname.endsWith("/rooms")
          ? t("meta.ownerSpaceRooms")
          : /^\/owner\/spaces\/[^/]+\/addons$/.test(pathname)
            ? t("meta.ownerSpaceAddons")
            : /^\/owner\/spaces\/[^/]+\/checkin$/.test(pathname)
            ? t("meta.ownerSpaceCheckin")
            : t(`owner.tab-${current}`);
  return (
    <DashboardShell
      mode="owner"
      title={title}
      back={pathname.startsWith("/owner/spaces/") ? { href: "/owner/spaces", label: t("spaces.backToList") } : undefined}
      sidebar={{
        label: t("owner.sections"),
        home: { href: caps.includes("spaces") ? "/owner/dashboard" : HOSTING_HOME[caps[0]], label: t("nav.ownerDashboard") },
        badge: t("nav.groupOwner"),
        extra: caps.length < CAPABILITIES.length ? { href: "/become-a-partner", label: t("owner.moreHosting") } : undefined,
        items: ownerNavFor(caps).map(({ id, href, icon }) => ({
          href,
          label: t(`owner.tab-${id}`),
          icon,
          current: id === current,
          count: id === "bookings" ? waiting : 0,
          countLabel: t("owner.waiting", { count: waiting }),
        })),
      }}
    >
      <OwnerContext value={owner}>{children}</OwnerContext>
      <Toast message={message} onClose={() => setMessage(null)} />
    </DashboardShell>
  );
}
