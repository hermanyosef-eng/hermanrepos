"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import type { AdminCommunity, CommunityStatus } from "@/lib/community";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";

const STATUSES: CommunityStatus[] = ["PENDING_APPROVAL", "APPROVED", "REJECTED"];

export function CommunitiesAdmin() {
  const session = useAdminSession();
  return session && <Content />;
}

function Content() {
  const t = useTranslations("community");
  const [status, setStatus] = useState<CommunityStatus>("PENDING_APPROVAL");
  const [rows, setRows] = useState<AdminCommunity[] | null>(null);
  const [rejecting, setRejecting] = useState<AdminCommunity | null>(null);
  const load = useCallback(async () => setRows(await api<AdminCommunity[]>(`/admin/communities?status=${status}`)), [status]);
  const { error, run } = useAdminActions(load);

  return (
    <div className="grid grid-cols-1 gap-5">
      <div role="group" aria-label={t("status")} className="flex flex-wrap gap-2">
        {STATUSES.map((s) => (
          <button key={s} type="button" aria-pressed={s === status} onClick={() => setStatus(s)} className="glass-pill min-h-11 px-4 text-sm font-semibold aria-pressed:bg-brand aria-pressed:text-on-brand">
            {t(`status-${s}`)}
          </button>
        ))}
      </div>
      <FormError error={error} />
      {!rows && !error && <p role="status">{t("loading")}</p>}
      {rows?.length === 0 && <p className="glass-panel p-6">{t("adminEmpty")}</p>}
      {rows && rows.length > 0 && (
        <div className="glass-panel overflow-x-auto p-2">
          <table className="w-full min-w-[40rem] text-start text-sm">
            <thead>
              <tr>
                {(["name", "leader", "city", "membersColumn", "action"] as const).map((key) => (
                  <th key={key} className="p-3 text-start font-semibold">
                    {t(key)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((c) => (
                <tr key={c.id} className="border-t border-zinc-200 align-top dark:border-white/10">
                  <td className="p-3">
                    <span dir="auto" className="font-semibold">
                      {c.name}
                    </span>
                    <span className="block text-zinc-500">{t(`category-${c.category}`)}</span>
                    {/* Admin menilai isi dan link grupnya sebelum menyetujui. */}
                    <details className="max-w-xs">
                      <summary className="cursor-pointer underline">{t("description")}</summary>
                      <p dir="auto" className="whitespace-pre-line wrap-anywhere">
                        {c.description}
                      </p>
                      {c.invite_url && <p className="wrap-anywhere text-zinc-500">{c.invite_url}</p>}
                    </details>
                  </td>
                  <td className="p-3">
                    {c.leader_name}
                    <span className="block text-zinc-500">{c.leader_email}</span>
                  </td>
                  <td className="p-3">{c.city}</td>
                  <td className="p-3">{c.member_count}</td>
                  <td className="p-3">
                    <div className="flex flex-wrap gap-2">
                      {c.status === "PENDING_APPROVAL" && (
                        <button type="button" className="btn min-h-11" onClick={() => void run(() => api(`/admin/communities/${c.id}/approve`, { method: "POST" }))}>
                          {t("approve")}
                        </button>
                      )}
                      {c.status !== "REJECTED" && (
                        <button type="button" className="btn-quiet min-h-11" onClick={() => setRejecting(c)}>
                          {t(c.status === "APPROVED" ? "takeDown" : "reject")}
                        </button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {rejecting && (
        <Modal title={`${t(rejecting.status === "APPROVED" ? "takeDown" : "reject")}: ${rejecting.name}`} onClose={() => setRejecting(null)}>
          <form
            action={(form) => {
              const reason = String(form.get("reason"));
              void run(() => api(`/admin/communities/${rejecting.id}/reject`, { method: "POST", body: { rejection_reason: reason } }));
              setRejecting(null);
            }}
            className="grid gap-3"
          >
            <label className="field">
              {t("reason")}
              <textarea name="reason" required minLength={3} maxLength={500} rows={3} className="glass-input" />
            </label>
            <button className="btn min-h-11">{t("send")}</button>
          </form>
        </Modal>
      )}
    </div>
  );
}
