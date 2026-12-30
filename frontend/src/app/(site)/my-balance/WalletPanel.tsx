"use client";

import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { BankAccounts } from "@/components/BankAccounts";
import { FormError } from "@/components/FormError";
import { useRegionConfig } from "@/components/RegionConfig";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { newKey } from "@/lib/newKey";
import type { BankAccount, Profile, Wallet } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** Isi saldo, rekening tujuan, dan penarikan. Hanya untuk customer. */
export function WalletPanel({ onChanged }: { onChanged: () => Promise<void> }) {
  const t = useTranslations("wallet");
  const f = useFormat();
  const { currency: home } = useRegionConfig();
  const [data, setData] = useState<{ wallet: Wallet; accounts: BankAccount[]; profile: Profile } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    try {
      const [wallet, accounts, profile] = await Promise.all([api<Wallet>("/wallet"), api<BankAccount[]>("/bank-accounts/me"), api<Profile>("/users/me")]);
      setData({ wallet, accounts, profile });
      setError(null);
    } catch (err) {
      setError(toApiError(err));
    }
  }, []);
  useEffect(() => void load(), [load]);

  if (!data) return <FormError error={error} />;
  const { wallet, accounts, profile } = data;
  const rules = wallet.rules.find((r) => r.currency === home) ?? wallet.rules[0];
  if (!rules) return null;
  const money = (n: number) => f.money(n, rules.currency);

  return (
    <>
      {wallet.topup_enabled && (
        <section className="glass-panel grid gap-4 p-6 sm:p-8" aria-labelledby="topup">
          <h2 id="topup">{t("topupTitle")}</h2>
          <p className="text-pretty text-zinc-600 dark:text-zinc-300">{t("topupNote", { max: money(rules.max_balance) })}</p>
          <AmountForm
            label={t("amount")}
            min={rules.min_topup}
            hint={t("minimum", { amount: money(rules.min_topup) })}
            action={t("topup")}
            send={async (amount) => {
              const res = await api<{ payment_url: string }>("/wallet/topups", { method: "POST", body: { amount, currency: rules.currency } });
              window.location.assign(res.payment_url);
              return "";
            }}
          />
        </section>
      )}
      <section className="glass-panel grid gap-5 p-6 sm:p-8" aria-labelledby="withdraw">
        <h2 id="withdraw">{t("withdrawTitle")}</h2>
        {!wallet.verified && (
          <p className="font-semibold">
            {t("needKyc")}{" "}
            <a href="/profile#identity" className="text-brand underline underline-offset-4">
              {t("verifyNow")}
            </a>
          </p>
        )}
        <BankAccounts country={profile.registered_country} accounts={accounts} onChanged={load} />
        {wallet.verified && accounts.length > 0 && (
          <AmountForm
            label={t("amount")}
            min={rules.min_withdrawal}
            hint={`${t("minimum", { amount: money(rules.min_withdrawal) })} ${rules.withdrawal_fee > 0 ? t("fee", { amount: money(rules.withdrawal_fee) }) : t("noFee")}`}
            action={t("withdraw")}
            done={t("requested")}
            send={async (amount, key) => {
              await api("/wallet/withdrawals", { method: "POST", body: { amount, currency: rules.currency }, headers: { "Idempotency-Key": key } });
              await Promise.all([load(), onChanged()]);
              return t("requested");
            }}
          />
        )}
        {wallet.withdrawals.length > 0 && (
          <ul>
            {wallet.withdrawals.map((w) => (
              <li key={w.id} className="flex flex-wrap items-start justify-between gap-2 border-t border-zinc-900/10 py-3 dark:border-white/10">
                <div className="min-w-0">
                  <p className="font-semibold tabular-nums">
                    <bdi dir="ltr">{f.money(w.amount, w.currency)}</bdi>
                  </p>
                  <p className="text-sm text-zinc-600 dark:text-zinc-300">
                    {w.bank_name} <bdi dir="ltr">{w.account_number}</bdi>, {f.mediumDate(w.created_at)}
                  </p>
                  {w.note && (
                    <p className="wrap-anywhere text-sm" dir="auto">
                      {w.note}
                    </p>
                  )}
                </div>
                <p className="font-semibold">{t(`status${w.status}`)}</p>
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}

interface AmountProps {
  label: string;
  min: number;
  hint: string;
  action: string;
  done?: string;
  send: (amount: number, key: string) => Promise<string>;
}

function AmountForm({ label, min, hint, action, send }: AmountProps) {
  const [message, setMessage] = useState("");
  const { error, busy, run } = useSubmit(setMessage);
  // Pengiriman ulang untuk nominal yang sama memakai kunci yang sama, jadi saldo tidak terpotong dua kali.
  const request = useRef({ amount: 0, key: "" });

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const amount = Number(new FormData(form).get("amount"));
    if (request.current.amount !== amount) request.current = { amount, key: newKey() };
    setMessage("");
    void run(async () => {
      const result = await send(amount, request.current.key);
      request.current = { amount: 0, key: "" };
      form.reset();
      return result;
    });
  }

  return (
    <form onSubmit={submit} className="grid gap-3">
      <label className="field">
        {label}
        <input name="amount" type="number" required min={min} step={1} inputMode="numeric" dir="ltr" className="glass-input" />
        <span className="field-hint">{hint}</span>
      </label>
      <FormError error={error} />
      {message && (
        <p role="status" className="font-semibold text-emerald-700 dark:text-emerald-300">
          {message}
        </p>
      )}
      <button className="btn justify-self-start" disabled={busy}>
        {action}
      </button>
    </form>
  );
}
