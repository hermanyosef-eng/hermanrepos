"use client";

import { Globe } from "lucide-react";
import { useRouter } from "next/navigation";
import { usePath } from "@/lib/usePath";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { DashboardShell } from "@/components/DashboardShell";
import { Toast } from "@/components/Toast";
import { GATE_EVENT } from "@/lib/adminGate";
import { adminNavFor, adminPage } from "@/lib/adminNav";
import { isSuperadmin } from "@/lib/roles";
import type { Session } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";
import { usePendingRefunds } from "@/lib/usePendingRefunds";

const ToastContext = createContext<(message: string) => void>(() => undefined);
/** Menampilkan pesan sukses yang tetap ada setelah pindah halaman di dalam /admin. */
export const useAdminToast = () => useContext(ToastContext);

/** Kerangka semua halaman admin. Login dan penerimaan undangan ada di app/(site)/admin, jadi tampil tanpa sidebar. */
export function AdminShell({ children }: { children: ReactNode }) {
  const session = useAdminSession();
  return session && <Shell session={session}>{children}</Shell>;
}

function Shell({ session, children }: { session: Session; children: ReactNode }) {
  const t = useTranslations();
  const pathname = usePath();
  const page = adminPage(pathname);
  const [message, setMessage] = useState<string | null>(null);
  const title = pathname === "/admin/blog/new" ? "meta.blogNew" : /^\/admin\/blog\/.+\/edit$/.test(pathname) ? "meta.blogEdit" : page.label;
  const router = useRouter();
  // Password habis atau identitas ditolak saat halamannya sedang terbuka.
  useEffect(() => {
    const go = (e: Event) => router.replace((e as CustomEvent<string>).detail);
    window.addEventListener(GATE_EVENT, go);
    return () => window.removeEventListener(GATE_EVENT, go);
  }, [router]);
  const refunds = usePendingRefunds(true, page.href);
  const role = session.user.role;
  const nav = adminNavFor(role);
  const item = ({ href, label, icon }: (typeof nav.main)[number]) => ({
    href,
    label: t(label),
    icon,
    current: href === page.href,
    count: href === "/admin/cancellations" ? refunds : 0,
  });
  return (
    <DashboardShell
      mode="admin"
      title={t(title)}
      sidebar={{
        label: t("nav.adminMenu"),
        home: { href: "/admin", label: t("nav.adminPortal") },
        badge: t(`roles.${role}`),
        items: nav.main.map(item),
        more: { label: t(isSuperadmin(role) ? "nav.operations" : "nav.system"), items: nav.more.map(item) },
        back: { label: t("nav.viewSite"), icon: Globe },
      }}
    >
      <ToastContext value={setMessage}>{children}</ToastContext>
      <Toast message={message} onClose={() => setMessage(null)} />
    </DashboardShell>
  );
}
