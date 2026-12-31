"use client";

import { ArrowDownLeft, ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { useRegionConfig } from "@/components/RegionConfig";
import { useFormat } from "@/lib/format";
import type { Balance, BalanceTransaction } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { Packages } from "./Packages";
import { WalletPanel } from "./WalletPanel";

export function MyBalance() {
  const t = useTranslations("balance");
  const f = useFormat();
  const { currency: home } = useRegionConfig();
  const session = useSession();
  const signedIn = !!session;
  const [data, setData] = useState<Balance | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    if (!signedIn) return;
    try {
      setData(await api<Balance>("/users/me/balance"));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [signedIn]);
  useEffect(() => void load(), [load]);

  return (
    <div className="grid max-w-3xl grid-cols-1 gap-4 py-4">
      <h1>{t("title")}</h1>
      <FormError error={error} />
      {session === null && (
        <Link href="/auth?next=/my-balance" className="btn justify-self-start">
          {t("signIn")}
        </Link>
      )}
      {signedIn && !data && !error && <p role="status">{t("loading")}</p>}
      {signedIn && data && (
        <>
          <section className="glass-panel grid gap-2 p-6 sm:p-8" aria-labelledby="saldo">
            <h2 id="saldo" className="text-base font-semibold text-zinc-600 dark:text-zinc-300">
              {t("current")}
            </h2>
            {(data.balances.length > 0 ? data.balances : [{ currency: home, balance: 0 }]).map((b) => (
              <p key={b.currency} className="text-4xl font-semibold tracking-[-0.03em] tabular-nums sm:text-6xl">
                <bdi dir="ltr">{f.money(b.balance, b.currency)}</bdi>
              </p>
            ))}
            <p className="text-pretty text-zinc-600 dark:text-zinc-300">{t("note")}</p>
          </section>
          {session.user.role === "customer" && <WalletPanel onChanged={load} />}
          {session.user.role === "customer" && <Packages />}
          <section className="glass-panel p-6 sm:p-8" aria-labelledby="mutasi">
            <h2 id="mutasi" className="mb-2">
              {t("history")}
            </h2>
            {data.transactions.length === 0 ? (
              <p>{t("empty")}</p>
            ) : (
              <ul>
                {data.transactions.map((x) => (
                  <Row key={x.id} item={x} />
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  );
}

const INCOMING: BalanceTransaction["type"][] = ["REFUND_CREDIT", "TOPUP", "WITHDRAWAL_RETURN"];

function Row({ item: x }: { item: BalanceTransaction }) {
  const t = useTranslations("balance");
  const f = useFormat();
  const incoming = INCOMING.includes(x.type);
  const Icon = incoming ? ArrowDownLeft : ArrowUpRight;
  return (
    <li className="flex items-start gap-3 border-t border-zinc-900/10 py-4 first:border-t-0 last:pb-0 dark:border-white/10">
      <span className="grid size-10 shrink-0 place-items-center rounded-full bg-zinc-900/[0.06] dark:bg-white/10">
        <Icon className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
        <span className="sr-only">{incoming ? t("in") : t("out")}</span>
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-x-4 gap-y-1 sm:flex-row sm:justify-between">
        <div className="min-w-0">
          <p className="font-semibold">{t(`type${x.type}`)}</p>
          <p className="wrap-anywhere" dir="auto">
            {x.description}
          </p>
          <p className="text-sm text-zinc-500 dark:text-zinc-400">
            <time dateTime={x.created_at}>{f.mediumDate(x.created_at)}</time>
          </p>
          {x.booking_id && (
            <Link href={`/my-bookings#booking-${x.booking_id}`} className="font-semibold text-brand underline underline-offset-4" aria-label={t("viewBookingOf", { space: x.description })}>
              {t("viewBooking")}
            </Link>
          )}
        </div>
        <div className="tabular-nums sm:text-end">
          <p className={`font-semibold ${incoming ? "text-emerald-700 dark:text-emerald-300" : ""}`}>
            <bdi dir="ltr">
              {incoming ? "+" : "−"}
              {f.money(x.amount, x.currency)}
            </bdi>
          </p>
          <p className="text-sm text-zinc-500 dark:text-zinc-400">{t.rich("after", { amount: f.money(x.balance_after, x.currency), b: (chunks) => <bdi dir="ltr">{chunks}</bdi> })}</p>
        </div>
      </div>
    </li>
  );
}
