"use client";

import Link from "next/link";
import { useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { MyCommunity } from "@/lib/community";

/** Bergabung hanya setelah ditekan, bukan begitu link-nya dibuka. */
export function JoinCommunity({ code }: { code: string }) {
  const t = useTranslations("community");
  const [joined, setJoined] = useState<MyCommunity | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const join = () =>
    void api<MyCommunity>("/communities/join", { method: "POST", body: { code } })
      .then((c) => {
        setJoined(c);
        setError(null);
      })
      .catch((err: unknown) => setError(toApiError(err)));

  return (
    <div className="glass-panel mx-auto grid w-full max-w-md gap-4 p-6">
      <h1 className="text-2xl">{t("joinTitle")}</h1>
      <FormError error={error} />
      {joined ? (
        <>
          <p role="status">{t("joined", { name: joined.name })}</p>
          <Link href="/community/create" className="btn min-h-11">
            {t("mine")}
          </Link>
        </>
      ) : (
        <>
          <p>{code ? t("joinIntro") : t("joinMissing")}</p>
          <button type="button" className="btn min-h-11" disabled={!code} onClick={join}>
            {t("joinAction")}
          </button>
        </>
      )}
    </div>
  );
}
