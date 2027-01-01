"use client";

import type { Complaint } from "@/lib/complaints";
import { ChevronRight } from "lucide-react";
import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { Stats } from "@/app/owner/dashboard/Stats";
import { FormError } from "@/components/FormError";
import { api, apiPage } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { isAdmin, isSuperadmin } from "@/lib/roles";
import type { AdminNotifications, BlogPost, KycReview, Payout, Space, Ticket, UserView } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";

interface Numbers {
  refunds: number;
  pendingSpaces: number;
  tickets: number;
  kyc: number;
  payouts: number;
  complaints: number;
  users: number;
  liveSpaces: number;
  posts: number;
}

export function Overview() {
  const session = useAdminSession();
  if (!session) return null;
  return isSuperadmin(session.user.role) ? <SystemContent /> : <Content />;
}

/** Superadmin melihat akun dan sistem. Antrean customer dan space owner ada di ringkasan co-admin. */
function SystemContent() {
  const t = useTranslations();
  const f = useFormat();
  const [data, setData] = useState<{ kyc: number; users: UserView[] } | null>(null);
  const load = useCallback(async () => {
    const [kyc, users] = await Promise.all([api<KycReview[]>("/admin/kyc?status=PENDING"), api<UserView[]>("/admin/users")]);
    setData({ kyc: kyc.length, users });
  }, []);
  const { error } = useAdminActions(load);
  if (!data) return error ? <FormError error={error} /> : <p role="status">{t("admin.loading")}</p>;
  return (
    <div className="grid gap-5">
      <Stats
        items={[
          { label: t("admin.totalUsers"), value: f.number(data.users.length) },
          { label: t("admin.totalAdmins"), value: f.number(data.users.filter((u) => isAdmin(u.role)).length) },
          { label: t("admin.inactiveUsers"), value: f.number(data.users.filter((u) => !u.is_active).length) },
        ]}
      />
      <Links
        title={t("admin.manage")}
        items={[
          { href: "/admin/users", label: t("meta.users") },
          { href: "/admin/verifications", label: t("admin.todoKyc"), count: data.kyc },
          { href: "/admin/invitations", label: t("meta.adminInvitations") },
          { href: "/admin/metrics", label: t("meta.adminMetrics") },
          { href: "/admin/logs", label: t("meta.adminLogs") },
        ]}
      />
    </div>
  );
}

/** Daftar tautan ke halaman kerja. count kosong berarti halamannya bukan antrean. */
function Links({ title, items }: { title: string; items: { href: string; label: string; count?: number }[] }) {
  const f = useFormat();
  return (
    <section className="glass-panel p-3 sm:p-5">
      <h2 className="px-3 pt-2 pb-1">{title}</h2>
      <ul>
        {items.map((item) => (
          <li key={item.href}>
            <Link
              href={item.href}
              className="flex min-h-14 items-center gap-3 rounded-2xl px-3 transition-all duration-300 hover:bg-zinc-900/[0.06] active:scale-[0.995] dark:hover:bg-white/10"
            >
              <span className="flex-1">{item.label}</span>
              {item.count !== undefined && <span className={item.count ? "badge-warning" : "text-zinc-500 dark:text-zinc-400"}>{f.number(item.count)}</span>}
              <ChevronRight className="size-4 shrink-0 text-zinc-500 rtl:-scale-x-100 dark:text-zinc-400" strokeWidth={1.75} aria-hidden />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

function Content() {
  const t = useTranslations("admin");
  const complaintText = useTranslations("complaints");
  const f = useFormat();
  const [n, setN] = useState<Numbers | null>(null);
  const load = useCallback(async () => {
    const [refunds, pending, live, tickets, kyc, payouts, users, posts, complaints] = await Promise.all([
      api<AdminNotifications>("/admin/notifications"),
      apiPage<Space>("/admin/spaces?status=pending"),
      apiPage<Space>("/admin/spaces?status=live"),
      api<Ticket[]>("/admin/tickets?status=OPEN"),
      api<KycReview[]>("/admin/kyc?status=PENDING"),
      api<Payout[]>("/admin/payouts?status=PENDING"),
      api<UserView[]>("/admin/users"),
      api<BlogPost[]>("/admin/blog/posts"),
      api<Complaint[]>("/admin/complaints"),
    ]);
    setN({
      refunds: refunds.count,
      pendingSpaces: pending.total,
      tickets: tickets.length,
      kyc: kyc.length,
      payouts: payouts.length,
      complaints: complaints.filter((c) => c.status === "AGREED" || c.status === "ESCALATED").length,
      users: users.length,
      liveSpaces: live.total,
      posts: posts.filter((p) => p.status === "PUBLISHED").length,
    });
  }, []);
  const { error } = useAdminActions(load);

  if (!n) return error ? <FormError error={error} /> : <p role="status">{t("loading")}</p>;
  const todo = [
    { href: "/admin/cancellations", label: t("refunds"), count: n.refunds },
    { href: "/admin/payouts", label: t("todoPayouts"), count: n.payouts },
    { href: "/admin/payouts", label: complaintText("todo"), count: n.complaints },
    { href: "/admin/spaces", label: t("todoSpaces"), count: n.pendingSpaces },
    { href: "/admin/verifications", label: t("todoKyc"), count: n.kyc },
    { href: "/admin/tickets", label: t("todoTickets"), count: n.tickets },
  ];
  return (
    <div className="grid gap-5">
      <Links title={t("todo")} items={todo} />
      <Stats
        items={[
          { label: t("totalUsers"), value: f.number(n.users) },
          { label: t("totalSpaces"), value: f.number(n.liveSpaces) },
          { label: t("totalPosts"), value: f.number(n.posts) },
        ]}
      />
    </div>
  );
}
