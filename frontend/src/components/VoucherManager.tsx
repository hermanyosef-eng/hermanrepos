"use client";

import { Plus } from "lucide-react";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { Toggle } from "@/components/Toggle";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { useVoucherRequirements } from "@/lib/useVoucherRequirements";
import type { Space, Voucher } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { VOUCHER_BADGE, voucherStatus } from "@/lib/vouchers";
import { VoucherForm } from "./VoucherForm";

/** Daftar voucher buatan admin (tanpa spaces) atau buatan owner. */
export function VoucherManager({ path, spaces }: { path: "/admin/vouchers" | "/owner/vouchers"; spaces?: Space[] }) {
  const t = useTranslations();
  const [list, setList] = useState<Voucher[] | null>(null);
  const [editing, setEditing] = useState<Voucher | "new" | null>(null);
  const [deleting, setDeleting] = useState<Voucher | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => setList(await api<Voucher[]>(path)), [path]);
  const { error, run, send } = useAdminActions(load);

  async function toggle(v: Voucher) {
    setBusy(true);
    await send("PATCH", `${path}/${v.id}`, { is_active: !v.is_active });
    setBusy(false);
  }

  return (
    <>
      <FormError error={error} />
      {!list && !error && <p role="status">{t("vouchers.loading")}</p>}
      {list && (
        <button type="button" className="btn justify-self-start gap-2" onClick={() => setEditing("new")}>
          <Plus className="size-5" strokeWidth={1.75} aria-hidden />
          {t("vouchers.add")}
        </button>
      )}
      {list?.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("vouchers.empty")}</p>}
      {list && list.length > 0 && (
        <ul className="grid gap-4 xl:grid-cols-2">
          {list.map((v) => (
            <VoucherCard
              key={v.id}
              voucher={v}
              space={spaces?.find((s) => s.id === v.space_id)?.title}
              scope={spaces ? "owner" : "admin"}
              action={<Toggle label={t("vouchers.turnOn", { code: v.code })} on={v.is_active} disabled={busy} onClick={() => void toggle(v)} />}
            >
              <button type="button" className="btn-quiet" aria-label={t("common.editItem", { name: v.code })} onClick={() => setEditing(v)}>
                {t("common.edit")}
              </button>
              <button
                type="button"
                className="btn-quiet text-danger dark:text-danger-soft"
                aria-label={t("common.deleteItem", { name: v.code })}
                onClick={() => setDeleting(v)}
              >
                {t("common.delete")}
              </button>
            </VoucherCard>
          ))}
        </ul>
      )}
      {editing && (
        <VoucherForm
          path={path}
          voucher={editing === "new" ? undefined : editing}
          spaces={spaces}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            void run();
          }}
        />
      )}
      {deleting && (
        <Modal title={t("vouchers.deleteTitle")} onClose={() => setDeleting(null)}>
          <p className="wrap-anywhere">{t("vouchers.deleteNote", { code: deleting.code })}</p>
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={() => setDeleting(null)}>
              {t("common.cancel")}
            </button>
            <button
              type="button"
              className="btn-danger"
              onClick={() => {
                setDeleting(null);
                void send("DELETE", `${path}/${deleting.id}`);
              }}
            >
              {t("common.delete")}
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}

interface CardProps {
  voucher: Voucher;
  /** platform: voucher admin dilihat dari sisi owner. */
  scope: "admin" | "owner" | "platform";
  space?: string;
  action: React.ReactNode;
  children?: React.ReactNode;
}

export function VoucherCard({ voucher: v, scope, space, action, children }: CardProps) {
  const t = useTranslations("vouchers");
  const freeItem = useTranslations("addons");
  const f = useFormat();
  const requirements = useVoucherRequirements();
  const status = voucherStatus(v, Date.now());
  const facts = [
    v.max_discount_amount !== null && t("upTo", { amount: f.money(v.max_discount_amount, v.currency) }),
    v.min_transaction > 0 && t("minimum", { amount: f.money(v.min_transaction, v.currency) }),
    v.usage_limit !== null ? t("used", { used: v.used_count, limit: v.usage_limit }) : t("usedUnlimited", { used: v.used_count }),
    scope === "owner" && (space ?? t("allSpaces")),
    scope === "admin" && t("activations", { count: v.activations }),
    v.starts_at && t("from", { time: f.fullTime(v.starts_at) }),
    v.ends_at && t("until", { time: f.fullTime(v.ends_at) }),
    ...requirements(v),
  ];
  return (
    <li className="glass-panel grid content-start gap-4 p-5 sm:p-6">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className="wrap-anywhere">
            <bdi>{v.code}</bdi>
            {v.is_public && <span className="badge-info ms-2 align-middle text-xs">{t("public")}</span>}
          </h3>
          <p dir="auto" className="wrap-anywhere text-zinc-600 dark:text-zinc-300">
            {v.name}
          </p>
        </div>
        {action}
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <p className="text-3xl font-semibold tabular-nums">{[v.discount_percent > 0 && t("off", { percent: f.percent(v.discount_percent) }), v.free_addon_name && freeItem("freeItem", { name: v.free_addon_name })].filter(Boolean).join(" + ")}</p>
        <span className={VOUCHER_BADGE[status]}>{t(`status-${status}`)}</span>
      </div>
      <ul className="text-sm text-zinc-600 dark:text-zinc-300">{facts.map((x) => x && <li key={x}>{x}</li>)}</ul>
      {children && <div className="flex flex-wrap gap-2 self-end">{children}</div>}
    </li>
  );
}
