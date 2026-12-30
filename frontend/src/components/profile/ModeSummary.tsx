"use client";

import Link from "next/link";
import { useEffect, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import { usePhoneLabel, useRegionConfig } from "@/components/RegionConfig";
import { useFormat } from "@/lib/format";
import { isAdmin } from "@/lib/roles";
import { VerifiedBadge } from "@/components/VerifiedBadge";
import { KYC_BADGE } from "@/lib/status";
import type { Balance, BankAccount, Profile } from "@/lib/types";

export type ProfileMode = "customer" | "owner" | "admin";

const DAY = 24 * 60 * 60 * 1000;

/** Keterangan akun yang penting di mode ini, di bawah nama dan foto. */
export function ModeSummary({ mode, profile }: { mode: ProfileMode; profile: Profile }) {
  if (mode === "admin") return <AdminSummary profile={profile} />;
  return mode === "owner" ? <OwnerSummary profile={profile} /> : <CustomerSummary profile={profile} />;
}

function AdminSummary({ profile }: { profile: Profile }) {
  const t = useTranslations("profile");
  const f = useFormat();
  const until = profile.password_expires_at;
  return (
    <Facts>
      <Fact label={t("passwordUntil")}>
        {until ? (
          <>
            {f.mediumDate(until)}{" "}
            <span className="font-normal text-zinc-600 dark:text-zinc-300">{t("daysLeft", { days: Math.max(0, Math.ceil((Date.parse(until) - Date.now()) / DAY)) })}</span>
          </>
        ) : (
          t("passwordNoLimit")
        )}
      </Fact>
      <Identity profile={profile} />
    </Facts>
  );
}

function OwnerSummary({ profile }: { profile: Profile }) {
  const t = useTranslations("profile");
  // Admin tidak punya rekening payout, dan backend menolak permintaannya.
  const member = !isAdmin(profile.role);
  const { data, error } = useLoad<BankAccount[]>(member ? "/bank-accounts/me" : null);
  const bank = data?.find((a) => a.is_primary) ?? data?.[0];
  return (
    <>
      <Facts>
        <Identity profile={profile} />
        {member && (
          <Fact label={t("bank")}>
            {bank ? (
              <>
                {bank.bank_name} <bdi dir="ltr">{bank.account_number}</bdi>
              </>
            ) : (
              data && t("bankNone")
            )}
          </Fact>
        )}
      </Facts>
      <FormError error={error} />
      {/* Setelah terverifikasi dan punya rekening, tidak ada lagi yang perlu diurus di onboarding. */}
      {member && !(profile.kyc_status === "VERIFIED" && bank) && (
        <Link href="/owner/onboarding" className="btn-quiet justify-self-start">
          {t("manageVerification")}
        </Link>
      )}
    </>
  );
}

function CustomerSummary({ profile }: { profile: Profile }) {
  const t = useTranslations();
  const f = useFormat();
  const phoneLabel = usePhoneLabel();
  const { currency: home } = useRegionConfig();
  const { data, error } = useLoad<Balance>("/users/me/balance");
  const balances = data && (data.balances.length > 0 ? data.balances : [{ currency: home, balance: 0 }]);
  return (
    <>
      <Facts>
        <Fact label={t("meta.myBalance")}>
          {balances?.map((b) => (
            <bdi key={b.currency} dir="ltr" className="block">
              {f.money(b.balance, b.currency)}
            </bdi>
          ))}
        </Fact>
        <Fact label={t("common.email")}>
          <Confirmed done={profile.is_verified} />
        </Fact>
        <Fact label={phoneLabel}>
          <Confirmed done={profile.phone_verified} />
        </Fact>
        <Identity profile={profile} />
      </Facts>
      <FormError error={error} />
      <Link href="/my-balance" className="btn-quiet justify-self-start">
        {t("profile.viewBalance")}
      </Link>
    </>
  );
}

const Facts = ({ children }: { children: ReactNode }) => (
  <dl className="flex flex-wrap gap-x-10 gap-y-4 border-t border-zinc-900/10 pt-5 dark:border-white/10">{children}</dl>
);

const Fact = ({ label, children }: { label: string; children: ReactNode }) => (
  <div className="grid content-start justify-items-start gap-1.5">
    <dt className="field-label">{label}</dt>
    <dd className="min-h-7 font-semibold">{children}</dd>
  </div>
);

function Confirmed({ done }: { done: boolean }) {
  const t = useTranslations();
  return <span className={done ? "badge-success" : "badge-warning"}>{done ? t("onboarding.confirmed") : t("profile.notConfirmed")}</span>;
}

function Identity({ profile }: { profile: Profile }) {
  const t = useTranslations();
  const status = profile.kyc_status;
  return (
    <Fact label={t("profile.identity")}>
      {profile.role === "superadmin" ? (
        t("profile.identityExempt")
      ) : status === "VERIFIED" ? (
        <VerifiedBadge />
      ) : (
        <span className={status ? KYC_BADGE[status] : "badge"}>{status ? t(`onboarding.status${status}`) : t("profile.identityNone")}</span>
      )}
    </Fact>
  );
}

function useLoad<T>(path: string | null) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    if (!path) return;
    api<T>(path)
      .then(setData)
      .catch((err: unknown) => setError(toApiError(err)));
  }, [path]);
  return { data, error };
}
