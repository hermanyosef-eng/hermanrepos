"use client";

import { useCallback, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { download } from "@/lib/download";
import { useFormat } from "@/lib/format";
import { PAYOUT_REQUEST_BADGE } from "@/lib/status";
import type { Payout, PayoutStatus } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { useAdminToast } from "../AdminShell";

const FILTERS = ["PENDING", "PROCESSING", "PAID", "REJECTED", ""] as const;
type Decision = Exclude<PayoutStatus, "PENDING">;

/** Antrean pencairan dana. Uangnya ditransfer admin di luar aplikasi; halaman ini mencatat statusnya. */
export function PayoutQueue() {
  const t = useTranslations("payouts");
  const common = useTranslations("common");
  const toast = useAdminToast();
  const [filter, setFilter] = useState<PayoutStatus | "">("PENDING");
  const [list, setList] = useState<Payout[] | null>(null);
  const [deciding, setDeciding] = useState<{ payout: Payout; to: Decision } | null>(null);
  const load = useCallback(async () => setList(await api<Payout[]>("/admin/payouts")), []);
  const { error, run } = useAdminActions(load);
  const me = useSession()?.user.id;
  const shown = list?.filter((p) => !filter || p.status === filter);
  return (
    <div className="grid grid-cols-1 gap-5">
      <div role="group" aria-label={t("filter")} className="flex flex-wrap gap-2">
        {FILTERS.map((value) => {
          const count = value === "PENDING" || value === "PROCESSING" ? (list?.filter((p) => p.status === value).length ?? 0) : 0;
          return (
            <button
              key={value}
              type="button"
              aria-pressed={filter === value}
              onClick={() => setFilter(value)}
              className="glass-pill min-h-11 px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
            >
              {value ? t(`status${value}`) : common("all")}
              {count > 0 && ` (${count})`}
            </button>
          );
        })}
      </div>
      <ExportMonth />
      <FormError error={error} />
      {!list && !error && <p role="status">{t("loading")}</p>}
      {shown?.length === 0 && <p className="glass-panel p-6">{t(filter === "PENDING" ? "queueEmpty" : "filterEmpty")}</p>}
      <ul className="grid gap-4">
        {shown?.map((p) => (
          <Row key={p.id} p={p} own={p.owner_id === me} onDecide={(to) => setDeciding({ payout: p, to })} />
        ))}
      </ul>
      {deciding && (
        <DecisionModal
          {...deciding}
          onClose={() => setDeciding(null)}
          onDone={(message) => {
            setDeciding(null);
            toast(message);
            void run();
          }}
          onStale={() => void run()}
        />
      )}
    </div>
  );
}

function Row({ p, own, onDecide }: { p: Payout; own: boolean; onDecide: (to: Decision) => void }) {
  const t = useTranslations("payouts");
  const f = useFormat();
  const open = p.status === "PENDING" || p.status === "PROCESSING";
  return (
    <li className="glass-panel grid gap-5 p-6 sm:p-8">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0">
          <p className="text-2xl font-semibold tabular-nums">{f.money(p.amount, p.currency)}</p>
          <p className="wrap-anywhere">
            <bdi>{p.owner_name || "-"}</bdi>, {f.fullTime(p.created_at)}
          </p>
        </div>
        <span className={PAYOUT_REQUEST_BADGE[p.status]}>{t(`status${p.status}`)}</span>
      </div>
      <dl className="flex flex-wrap gap-x-10 gap-y-3 [&_dd]:font-semibold [&_dt]:text-sm [&_dt]:text-zinc-600 dark:[&_dt]:text-zinc-300">
        <div>
          <dt>{t("bank")}</dt>
          <dd>{p.bank_name}</dd>
        </div>
        <div>
          <dt>{t("accountNumber")}</dt>
          <dd>
            <bdi dir="ltr">{p.account_number}</bdi>
          </dd>
        </div>
        <div>
          <dt>{t("accountHolder")}</dt>
          <dd>
            <bdi>{p.account_holder}</bdi>
          </dd>
        </div>
      </dl>
      {p.admin_note && (
        <p className="wrap-anywhere">
          {t("note")}: <bdi>{p.admin_note}</bdi>
        </p>
      )}
      {open && own && <p className="font-semibold">{t("own")}</p>}
      {open && !own && (
        <div className="flex flex-wrap gap-3">
          {p.status === "PENDING" && (
            <button type="button" className="btn" onClick={() => onDecide("PROCESSING")}>
              {t("doPROCESSING")}
            </button>
          )}
          <button type="button" className={p.status === "PENDING" ? "btn-quiet px-6" : "btn"} onClick={() => onDecide("PAID")}>
            {t("doPAID")}
          </button>
          <button type="button" className="btn-quiet px-6 text-danger dark:text-danger-soft" onClick={() => onDecide("REJECTED")}>
            {t("doREJECTED")}
          </button>
        </div>
      )}
    </li>
  );
}

function DecisionModal({ payout: p, to, onClose, onDone, onStale }: { payout: Payout; to: Decision; onClose: () => void; onDone: (message: string) => void; onStale: () => void }) {
  const t = useTranslations("payouts");
  const common = useTranslations("common");
  const f = useFormat();
  const { error, busy, run } = useSubmit(onDone);
  const rejecting = to === "REJECTED";
  const values = { amount: f.money(p.amount, p.currency), name: p.owner_name || p.account_holder };

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const admin_note = String(new FormData(e.currentTarget).get("admin_note"));
    void run(async () => {
      try {
        await api<Payout>(`/admin/payouts/${p.id}`, { method: "PATCH", body: { status: to, admin_note } });
      } catch (err) {
        onStale(); // Admin lain mungkin sudah memprosesnya.
        throw err;
      }
      return t(`saved${to}`, values);
    });
  }

  return (
    <Modal title={t(`do${to}`)} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <p>{t(`confirm${to}`, values)}</p>
        <label className="field">
          {rejecting ? t("noteRequired") : t("noteOptional")}
          <textarea name="admin_note" rows={3} maxLength={500} required={rejecting} dir="auto" className="glass-input" />
          <span className="field-hint">{t("noteHint")}</span>
        </label>
        <FormError error={error} />
        <div className="flex flex-wrap gap-3">
          <button className={rejecting ? "btn-danger" : "btn"} disabled={busy}>
            {t(`do${to}`)}
          </button>
          <button type="button" className="btn-quiet px-6" onClick={onClose}>
            {common("cancel")}
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Unduhan CSV semua payout yang diajukan dalam satu bulan, untuk pembukuan. */
function ExportMonth() {
  const t = useTranslations("payouts");
  const [month, setMonth] = useState(() => new Date().toISOString().slice(0, 7));
  const file = useSubmit(() => undefined);
  const save = () =>
    void file.run(async () => {
      const [year, m] = month.split("-");
      await download(`/admin/payouts/export?year=${year}&month=${Number(m)}`, `lockinspace-payouts-${month}.csv`);
      return "";
    });
  return (
    <div className="flex flex-wrap items-end gap-3">
      <label className="field">
        {t("exportMonth")}
        <input type="month" value={month} min="2020-01" onChange={(e) => setMonth(e.target.value)} className="glass-input" />
      </label>
      <button type="button" className="btn-quiet min-h-11" disabled={!month || file.busy} onClick={save}>
        {t("exportCsv")}
      </button>
      <FormError error={file.error} />
    </div>
  );
}
