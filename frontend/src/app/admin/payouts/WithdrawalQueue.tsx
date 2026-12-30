"use client";

import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Withdrawal, WithdrawalStatus } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** Penarikan saldo customer. Seperti payout owner, uangnya ditransfer admin di luar aplikasi. */
export function WithdrawalQueue() {
  const t = useTranslations("wallet");
  const [list, setList] = useState<Withdrawal[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const load = useCallback(async () => {
    try {
      setList(await api<Withdrawal[]>("/admin/withdrawals"));
      setError(null);
    } catch (err) {
      setError(toApiError(err));
    }
  }, []);
  useEffect(() => void load(), [load]);

  return (
    <div className="grid gap-4">
      <FormError error={error} />
      {!list && !error && <p role="status">{t("loading")}</p>}
      {list?.length === 0 && <p className="glass-panel p-6">{t("queueEmpty")}</p>}
      <ul className="grid gap-4">
        {list?.map((w) => (
          <Row key={w.id} w={w} onDone={load} />
        ))}
      </ul>
    </div>
  );
}

function Row({ w, onDone }: { w: Withdrawal; onDone: () => Promise<void> }) {
  const t = useTranslations("wallet");
  const f = useFormat();
  const [note, setNote] = useState("");
  const { error, busy, run } = useSubmit(() => undefined);
  const open = w.status === "PENDING" || w.status === "PROCESSING";
  const decide = (status: WithdrawalStatus) =>
    void run(async () => {
      try {
        await api(`/admin/withdrawals/${w.id}`, { method: "PATCH", body: { status, note } });
      } finally {
        await onDone(); // Admin lain mungkin sudah memprosesnya.
      }
      return "";
    });
  return (
    <li className="glass-panel grid gap-4 p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-2xl font-semibold tabular-nums">
            <bdi dir="ltr">{f.money(w.amount - w.fee, w.currency)}</bdi>
          </p>
          <p className="wrap-anywhere">
            <bdi>{w.user_name}</bdi>, {f.fullTime(w.created_at)}
          </p>
          <p className="wrap-anywhere font-semibold">
            {w.bank_name} <bdi dir="ltr">{w.account_number}</bdi>, <bdi>{w.account_holder_name}</bdi>
          </p>
          {w.note && <p className="wrap-anywhere">{w.note}</p>}
        </div>
        <p className="font-semibold">{t(`status${w.status}`)}</p>
      </div>
      {open && (
        <>
          <label className="field">
            {t("note")}
            <textarea value={note} onChange={(e) => setNote(e.target.value)} rows={2} maxLength={500} dir="auto" className="glass-input" />
          </label>
          <div className="flex flex-wrap gap-3">
            {w.status === "PENDING" && (
              <button type="button" className="btn-quiet px-6" disabled={busy} onClick={() => decide("PROCESSING")}>
                {t("doPROCESSING")}
              </button>
            )}
            <button type="button" className="btn" disabled={busy} onClick={() => decide("PAID")}>
              {t("doPAID")}
            </button>
            <button type="button" className="btn-quiet px-6 text-danger dark:text-danger-soft" disabled={busy || !note.trim()} onClick={() => decide("REJECTED")}>
              {t("doREJECTED")}
            </button>
          </div>
        </>
      )}
      <FormError error={error} />
    </li>
  );
}
