"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, ApiError, setSession, toApiError } from "@/lib/api";
import { takePendingOAuth } from "@/lib/oauth";
import type { Session } from "@/lib/types";

/** Menukar kode dari auth-service dengan sesi. Kodenya ada setelah "#", jadi tidak pernah sampai ke server Next.js. */
export function OAuthCallback() {
  const t = useTranslations("auth");
  const router = useRouter();
  const [error, setError] = useState<ApiError | null>(null);
  const started = useRef(false);

  useEffect(() => {
    if (started.current) return; // Kode hanya berlaku sekali, sedangkan Strict Mode menjalankan efek dua kali.
    started.current = true;
    const code = new URLSearchParams(window.location.hash.slice(1)).get("code");
    window.history.replaceState(null, "", window.location.pathname);
    const pending = takePendingOAuth();
    if (!code || !pending) return setError(new ApiError("", 401, [], "OAUTH_CODE_INVALID"));
    api<Session>("/auth/oauth/exchange", { method: "POST", body: { code, verifier: pending.verifier } })
      .then((session) => {
        setSession(session);
        const next = pending.next ?? "/explore";
        router.replace(session.user.profile_completed === false ? `/complete-profile?next=${encodeURIComponent(next)}` : next);
      })
      .catch((err: unknown) => setError(toApiError(err)));
  }, [router]);

  return (
    <div className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      {error ? (
        <>
          <FormError error={error} />
          <Link href="/auth" className="btn">
            {t("retry")}
          </Link>
        </>
      ) : (
        <p role="status">{t("finishing")}</p>
      )}
    </div>
  );
}
