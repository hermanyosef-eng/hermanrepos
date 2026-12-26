"use client";

import { Globe } from "lucide-react";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { DashboardShell } from "@/components/DashboardShell";
import { Toast } from "@/components/Toast";
import { GATE_EVENT } from "@/lib/adminGate";
import { adminNavFor, adminPage } from "@/lib/adminNav";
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
  const pathname = usePathname();
  const page = adminPage(pathname);
  const [message, setMessage] = useState<string | null>(null);
  const profile = pathname === "/admin/profile"; // Tidak ada di sidebar.
  const title = profile ? "meta.profileSecurity" : pathname === "/admin/blog/new" ? "meta.blogNew" : /^\/admin\/blog\/.+\/edit$/.test(pathname) ? "meta.blogEdit" : page.label;
  const router = useRouter();
  // Password habis atau identitas ditolak saat halamannya sedang terbuka.
  useEffect(() => {
    const go = (e: Event) => router.replace((e as CustomEvent<string>).detail);
    window.addEventListener(GATE_EVENT, go);
    return () => window.removeEventListener(GATE_EVENT, go);
  }, [router]);
  const refunds = usePendingRefunds(true, page.href);
  const role = session.user.role;
  return (
    <DashboardShell
      mode="admin"
      title={t(title)}
      menu={{ badge: t("nav.groupAdmin"), profileHref: "/admin/profile", profileLabel: t("meta.profileSecurity") }}
      sidebar={{
        label: t("nav.adminMenu"),
        home: { href: "/admin", label: t("nav.adminPortal") },
        badge: t(`roles.${role}`),
        items: adminNavFor(role).map(({ href, label, icon }) => ({
          href,
          label: t(label),
          icon,
          current: !profile && href === page.href,
          count: href === "/admin/cancellations" ? refunds : 0,
        })),
        back: { label: t("nav.viewSite"), icon: Globe },
      }}
    >
      <ToastContext value={setMessage}>{children}</ToastContext>
      <Toast message={message} onClose={() => setMessage(null)} />
    </DashboardShell>
  );
}
