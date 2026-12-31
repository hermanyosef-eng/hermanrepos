"use client";

import { MessageCircle } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { TalentDetail, TalentPackage } from "@/lib/talent";
import type { Conversation } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";

/** Paket, tombol Ajukan Job, dan Hubungi. */
export function TalentActions({ talent }: { talent: TalentDetail }) {
  const t = useTranslations("talent");
  const f = useFormat();
  const session = useSession();
  const router = useRouter();
  const [picked, setPicked] = useState<TalentPackage | null>(null);
  const [sent, setSent] = useState(false);
  const { error, busy, run } = useSubmit(() => undefined);
  const login = `/auth?next=${encodeURIComponent(`/talent/${talent.slug}`)}`;
  // Admin tidak memesan. Pemiliknya sendiri ditolak backend dengan pesan yang jelas.
  const canAct = !session || session.user.role === "customer";

  const contact = () =>
    session
      ? void run(async () => {
          const c = await api<Conversation>(`/talents/${talent.slug}/conversations`, { method: "POST" });
          router.push(`/messages?c=${c.id}`);
          return "";
        })
      : router.push(login);

  function request(form: FormData) {
    void run(async () => {
      await api(`/talents/${talent.slug}/jobs`, { method: "POST", body: { ...Object.fromEntries(form), package_id: picked?.id } });
      setPicked(null);
      setSent(true);
      return "";
    });
  }

  return (
    <section className="grid gap-3">
      <h2>{t("packages")}</h2>
      {talent.availability === "FULL" && <p className="badge-info justify-self-start">{t("full")}</p>}
      {sent && (
        <p role="status" className="glass-panel p-4">
          {t("requestSent")}{" "}
          <Link href="/talent/jobs" className="font-semibold underline underline-offset-4">
            {t("myJobs")}
          </Link>
        </p>
      )}
      <ul className="grid gap-3">
        {talent.packages.map((p) => (
          <li key={p.id} className="glass-panel grid gap-2 p-5">
            <h3 dir="auto">{p.title}</h3>
            <p className="text-lg font-bold tabular-nums">{f.money(p.price, p.currency)}</p>
            <p className="text-sm">{t("hours", { count: p.duration_hours })}</p>
            {p.description && <p dir="auto" className="text-sm whitespace-pre-line wrap-anywhere">{p.description}</p>}
            {canAct && (
              <button type="button" className="btn min-h-11" disabled={talent.availability === "FULL"} onClick={() => (session ? setPicked(p) : router.push(login))}>
                {t("request")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {canAct && (
        <button type="button" className="btn-quiet min-h-11 gap-2" disabled={busy} onClick={contact}>
          <MessageCircle className="size-5" strokeWidth={1.5} aria-hidden />
          {t("contact")}
        </button>
      )}
      <p className="text-sm text-zinc-600 dark:text-zinc-400">{t("payNote")}</p>
      {!picked && <FormError error={error} />}
      {picked && (
        <Modal title={`${t("request")}: ${picked.title}`} onClose={() => setPicked(null)}>
          <form action={request} className="grid gap-3">
            <label className="field">
              {t("date")}
              <input type="date" name="job_date" required className="glass-input" />
            </label>
            <label className="field">
              {t("location")}
              <input name="location" maxLength={200} className="glass-input" />
            </label>
            <label className="field">
              {t("note")}
              <textarea name="note" maxLength={1000} rows={3} className="glass-input" />
            </label>
            <FormError error={error} />
            <button className="btn min-h-11" disabled={busy}>
              {t("send")}
            </button>
          </form>
        </Modal>
      )}
    </section>
  );
}
