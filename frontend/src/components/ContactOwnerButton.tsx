"use client";

import { MessageCircle } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useTranslations } from "next-intl";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import type { Conversation } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { FormError } from "./FormError";

interface Props {
  spaceId: string;
  spaceTitle: string;
  /** Tombol tidak tampil untuk pemiliknya sendiri. */
  ownerId?: string;
  /** Halaman tujuan setelah login. */
  returnTo: string;
  className?: string;
}

/** Membuka chat dengan pemilik space. Tidak tampil untuk pemilik space dan admin, karena mereka tidak menyewa. */
export function ContactOwnerButton({ spaceId, spaceTitle, ownerId, returnTo, className = "" }: Props) {
  const t = useTranslations("space");
  const session = useSession();
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  if (session && (session.user.role !== "customer" || session.user.id === ownerId)) return null;

  async function open() {
    const login = `/auth?next=${encodeURIComponent(returnTo)}`;
    if (!session) return router.push(login);
    setBusy(true);
    setError(null);
    try {
      const c = await api<Conversation>("/conversations", { method: "POST", token: session.access_token, body: { space_id: spaceId } });
      router.push(`/messages?c=${c.id}`);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) {
        setSession(null);
        return router.push(login);
      }
      setError(apiErr);
      setBusy(false);
    }
  }

  return (
    <div className={`grid justify-items-start gap-3 ${className}`}>
      <button type="button" className="btn-quiet gap-2" disabled={busy} aria-label={t("contactAria", { space: spaceTitle })} onClick={() => void open()}>
        <MessageCircle className="size-5" strokeWidth={1.5} aria-hidden />
        {t("contact")}
      </button>
      <FormError error={error} />
    </div>
  );
}
