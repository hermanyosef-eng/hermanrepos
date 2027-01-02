"use client";

import { submitKeeping } from "@/lib/submitKeeping";
import { ExternalLink } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { leads, type Membership } from "@/lib/community";
import { useSession } from "@/lib/useSession";

/** Tombol minta bergabung, status permintaan, atau pintu ke grup untuk yang sudah anggota. */
export function JoinRequestBox({ slug }: { slug: string }) {
  const t = useTranslations("community");
  const session = useSession();
  const signedIn = !!session;
  const [membership, setMembership] = useState<Membership | null>(null);
  const [open, setOpen] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const path = `/communities/${encodeURIComponent(slug)}`;

  useEffect(() => {
    if (!signedIn) return;
    api<Membership>(`${path}/membership`)
      .then(setMembership)
      .catch(() => undefined);
  }, [signedIn, path]);

  const send = (form: FormData) =>
    api<Membership>(`${path}/join`, { method: "POST", body: { message: String(form.get("message") ?? "") } })
      .then((m) => {
        setMembership(m);
        setOpen(false);
        setError(null);
        return false; // modalnya sudah tertutup
      })
      .catch((err: unknown) => {
        setError(toApiError(err));
        return false;
      });

  if (session === undefined) return <div className="min-h-11" />;
  if (!session)
    return (
      <Link href={`/login?next=/community/${encodeURIComponent(slug)}`} className="btn min-h-11 w-fit">
        {t("requestJoin")}
      </Link>
    );
  if (!membership) return <div className="min-h-11" />;
  if (membership.status === "APPROVED")
    return (
      <div className="flex flex-wrap gap-2">
        <Link href={`/community/${slug}/inbox`} className="btn min-h-11">
          {t("openInbox")}
        </Link>
        {membership.invite_url && membership.platform && (
          <a href={membership.invite_url} target="_blank" rel="noopener noreferrer nofollow" className="btn-quiet min-h-11 gap-2">
            {t(`join-${membership.platform}`)}
            <ExternalLink className="size-4 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
          </a>
        )}
        {leads(membership.role) && (
          <Link href={`/community/${slug}/manage`} className="btn-quiet min-h-11">
            {t("managePanel")}
          </Link>
        )}
      </div>
    );
  if (membership.status === "PENDING")
    return (
      <p role="status" className="badge-info w-fit">
        {t("requestPending")}
      </p>
    );
  return (
    <>
      <button type="button" className="btn min-h-11 w-fit" onClick={() => setOpen(true)}>
        {t("requestJoin")}
      </button>
      {open && (
        <Modal title={t("requestJoin")} onClose={() => setOpen(false)}>
          <form onSubmit={submitKeeping(send)} className="grid gap-4">
            <label className="field">
              {t("requestMessage")}
              <textarea name="message" rows={4} maxLength={500} className="glass-input" placeholder={t("requestHint")} />
            </label>
            <FormError error={error} />
            <button className="btn min-h-11">{t("requestSend")}</button>
          </form>
        </Modal>
      )}
    </>
  );
}
