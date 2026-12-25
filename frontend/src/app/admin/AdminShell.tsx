"use client";

import { Globe } from "lucide-react";
import { usePathname } from "next/navigation";
import { createContext, useContext, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { DashboardShell } from "@/components/DashboardShell";
import { Toast } from "@/components/Toast";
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
  const title = pathname === "/admin/blog/new" ? "meta.blogNew" : /^\/admin\/blog\/.+\/edit$/.test(pathname) ? "meta.blogEdit" : page.label;
  const refunds = usePendingRefunds(true, page.href);
  const role = session.user.role;
  return (
    <DashboardShell
      side="start"
      title={t(title)}
      token={session.access_token}
      sidebar={{
        label: t("nav.adminMenu"),
        home: { href: "/admin", label: t("nav.adminPortal") },
        badge: t(`roles.${role}`),
        items: adminNavFor(role).map(({ href, label, icon }) => ({
          href,
          label: t(label),
          icon,
          current: href === page.href,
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
