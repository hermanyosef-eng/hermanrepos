"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { IdentityForm } from "@/components/IdentityForm";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { Kyc } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";

export function VerifyIdentity() {
  const t = useTranslations();
  const token = useAdminSession()?.access_token;
  const [kyc, setKyc] = useState<Kyc | null>();
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    if (!token) return;
    api<Kyc | null>("/kyc/me", { token })
      .then(setKyc)
      .catch((err: unknown) => setError(toApiError(err)));
  }, [token]);
  const sent = kyc && kyc.status !== "REJECTED";

  if (!token) return null;
  return (
    <div className="glass-panel mx-auto mt-6 grid max-w-3xl gap-5 p-5 sm:p-8">
      <div>
        <h1>{t("meta.verifyIdentity")}</h1>
        <p className="mt-2 text-pretty">{t("admin.identityNote")}</p>
      </div>
      <FormError error={error} />
      {kyc === undefined && !error && <p role="status">{t("onboarding.loading")}</p>}
      {sent && <p className="font-semibold">{t(`onboarding.status${kyc.status}`)}</p>}
      {kyc !== undefined && !sent && <IdentityForm token={token} kyc={kyc} onSubmitted={setKyc} />}
      {sent && (
        <Link href="/admin" className="btn justify-self-start">
          {t("admin.openPortal")}
        </Link>
      )}
    </div>
  );
}
