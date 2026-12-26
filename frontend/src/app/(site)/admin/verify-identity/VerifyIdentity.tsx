"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { IdentityForm } from "@/components/IdentityForm";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { Kyc, Profile } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";

export function VerifyIdentity() {
  const t = useTranslations();
  const signedIn = !!useAdminSession();
  const [kyc, setKyc] = useState<Kyc | null>();
  const [account, setAccount] = useState<Profile>();
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    if (!signedIn) return;
    Promise.all([api<Kyc | null>("/kyc/me"), api<Profile>("/users/me")])
      .then(([k, profile]) => {
        setKyc(k);
        setAccount(profile);
      })
      .catch((err: unknown) => setError(toApiError(err)));
  }, [signedIn]);
  const sent = kyc && kyc.status !== "REJECTED";

  if (!signedIn) return null;
  return (
    <div className="glass-panel mx-auto mt-6 grid max-w-3xl gap-5 p-5 sm:p-8">
      <div>
        <h1>{t("meta.verifyIdentity")}</h1>
        <p className="mt-2 text-pretty">{t("admin.identityNote")}</p>
      </div>
      <FormError error={error} />
      {kyc === undefined && !error && <p role="status">{t("onboarding.loading")}</p>}
      {sent && <p className="font-semibold">{t(`onboarding.status${kyc.status}`)}</p>}
      {kyc !== undefined && account && !sent && <IdentityForm kyc={kyc} account={account} onSubmitted={setKyc} />}
      {sent && (
        <Link href="/admin" className="btn justify-self-start">
          {t("admin.openPortal")}
        </Link>
      )}
    </div>
  );
}
