"use client";

import Link from "next/link";
import { useCallback, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Pager } from "@/components/Pager";
import { api, apiCounted } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Currency } from "@/lib/money";
import { PAYOUT_REQUEST_BADGE } from "@/lib/status";
import type { OwnerPayouts, Payout } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useSubmit } from "@/lib/useSubmit";
import { TABLE } from "../dashboard/Stats";
import { useOwner } from "../OwnerShell";

/** Penarikan saldo ke rekening utama owner. */
export function PayoutCard() {
  const t = useTranslations("payouts");
  const [data, setData] = useState<OwnerPayouts | null>(null);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const load = useCallback(async () => {
    const found = await apiCounted<OwnerPayouts>(`/owner/payouts?page=${page}`);
    setData(found.data);
    setTotal(found.total);
  }, [page]);
  const { error, run } = useAdminActions(load);
  return (
    <section className="grid grid-cols-1 gap-5" aria-labelledby="payout-title">
      <h2 id="payout-title">{t("title")}</h2>
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data?.balances.map((b) => <Withdraw key={b.currency} data={data} balance={b} onDone={() => void run()} />)}
      {data && <History rows={data.payouts} />}
      <Pager page={page} total={total} size={20} onPage={setPage} />
    </section>
  );
}

function Withdraw({ data, balance, onDone }: { data: OwnerPayouts; balance: { currency: Currency; available: number }; onDone: () => void }) {
  const t = useTranslations("payouts");
  const f = useFormat();
  const { toast } = useOwner();
  const [amount, setAmount] = useState(0);
  const { error, busy, run } = useSubmit((message) => {
    setAmount(0);
    toast(message);
    onDone();
  });
  const { bank_account: bank, kyc_verified: verified } = data;
  const money = (n: number) => f.money(n, balance.currency);
  const over = amount > balance.available;

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      await api<Payout>("/owner/payouts", { method: "POST", body: { amount, currency: balance.currency } });
      return t("requested", { amount: money(amount) });
    });
  }

  return (
    <form onSubmit={submit} className="glass-panel grid gap-6 p-6 sm:p-8 lg:grid-cols-2 lg:gap-10">
      <div className="grid content-start gap-5">
        <div>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("available")}</p>
          <p className="text-3xl font-semibold tabular-nums">{money(balance.available)}</p>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("availableNote")}</p>
        </div>
        <div>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("destination")}</p>
          {bank ? (
            <>
              <p className="font-semibold">
                {bank.bank_name} <bdi dir="ltr">{bank.account_number}</bdi>
              </p>
              <p>
                <bdi>{bank.account_holder_name}</bdi>
              </p>
              {!bank.is_verified && <p className="text-sm font-semibold text-amber-800 dark:text-amber-300">{t("bankUnverified")}</p>}
            </>
          ) : (
            <p>{t("noBank")}</p>
          )}
          <Link href="/owner/onboarding" className="inline-flex min-h-11 items-center font-semibold underline underline-offset-4">
            {bank ? t("changeBank") : t("addBank")}
          </Link>
        </div>
      </div>
      <div className="grid content-start gap-4">
        <label className="field">
          {t("amount", { currency: balance.currency })}
          <input
            inputMode="numeric"
            autoComplete="off"
            dir="ltr"
            value={amount ? f.number(amount) : ""}
            onChange={(e) => setAmount(Number(e.target.value.replace(/\D/g, "").slice(0, 13)))}
            aria-invalid={over}
            className="glass-input rtl:text-end"
          />
          {over && <span className="field-hint text-danger dark:text-danger-soft">{t("over", { amount: money(balance.available) })}</span>}
        </label>
        <div className="flex flex-wrap gap-3">
          <button className="btn" disabled={busy || !verified || !bank || amount === 0 || over}>
            {t("submit")}
          </button>
          <button type="button" className="btn-quiet px-6" disabled={balance.available === 0} onClick={() => setAmount(balance.available)}>
            {t("all")}
          </button>
        </div>
        {!verified && <p className="text-sm">{t("needsKyc")}</p>}
        <FormError error={error} />
      </div>
    </form>
  );
}

function History({ rows }: { rows: Payout[] }) {
  const t = useTranslations("payouts");
  const f = useFormat();
  if (rows.length === 0) return <p className="glass-panel p-6">{t("noHistory")}</p>;
  return (
    <div className="glass-panel overflow-x-auto p-3" tabIndex={0} role="region" aria-label={t("history")}>
      <table className={TABLE}>
        <thead>
          <tr>
            <th scope="col">{t("date")}</th>
            <th scope="col">{t("destination")}</th>
            <th scope="col" className="text-end">
              {t("amountShort")}
            </th>
            <th scope="col">{t("status")}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((p) => (
            <tr key={p.id}>
              <td className="whitespace-nowrap">{f.mediumDate(p.created_at)}</td>
              <td className="min-w-40">
                {p.bank_name} <bdi dir="ltr">{p.account_number}</bdi>
              </td>
              <td className="text-end font-semibold whitespace-nowrap tabular-nums">{f.money(p.amount, p.currency)}</td>
              <td className="min-w-40">
                <span className={PAYOUT_REQUEST_BADGE[p.status]}>{t(`status${p.status}`)}</span>
                {p.admin_note && (
                  <span className="mt-1 block text-sm wrap-anywhere" dir="auto">
                    {p.admin_note}
                  </span>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
