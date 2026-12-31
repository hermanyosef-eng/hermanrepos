"use client";

import { ArrowRight, CircleHelp, MailCheck } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Success } from "@/components/Success";
import { TicketList } from "@/components/TicketList";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { isAdmin } from "@/lib/roles";
import { CATEGORIES } from "@/lib/tickets";
import type { Session, Ticket } from "@/lib/types";
import { useSession } from "@/lib/useSession";

export function HelpCenter() {
  const t = useTranslations("tickets");
  const session = useSession();
  return (
    <div className={`mx-auto grid grid-cols-1 gap-5 py-4 ${session && !isAdmin(session.user.role) ? "" : "max-w-3xl"}`}>
      <h1>{t("helpTitle")}</h1>
      <Link
        href="/info/faqs"
        className="glass-panel flex items-center gap-4 rounded-[24px] px-5 py-4 transition-all duration-300 hover:bg-white/85 active:scale-[0.98] dark:hover:bg-zinc-800/70"
      >
        <CircleHelp className="size-6 shrink-0 text-brand" strokeWidth={1.5} aria-hidden />
        <span className="min-w-0 flex-1">
          {t("faqNote")} <span className="font-semibold underline decoration-brand decoration-2 underline-offset-4">{t("faqAction")}</span>
        </span>
        <ArrowRight className="size-5 shrink-0 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
      </Link>
      <div className="glass-panel grid gap-1 rounded-[24px] px-5 py-4">
        <h2>{t("talentTitle")}</h2>
        <p className="text-sm">{t("talentNote")}</p>
      </div>
      {session === undefined ? null : session && isAdmin(session.user.role) ? (
        <div className="glass-panel grid justify-items-start gap-4 p-6 sm:p-8">
          <p>{t("adminNote")}</p>
          <Link href="/admin/tickets" className="btn">
            {t("openInbox")}
          </Link>
        </div>
      ) : session ? (
        <Member session={session} />
      ) : (
        <Guest />
      )}
    </div>
  );
}

function Guest() {
  const t = useTranslations("tickets");
  const [email, setEmail] = useState<string | null>(null);
  if (!email) return <TicketForm onCreated={(ticket) => setEmail(ticket.guest_email)} />;
  return (
    <div role="status" className="glass-panel grid justify-items-start gap-4 p-6 sm:p-8">
      <MailCheck className="size-8 text-emerald-700 dark:text-emerald-300" strokeWidth={1.5} aria-hidden />
      <h2>{t("sent")}</h2>
      <p className="wrap-anywhere">{t.rich("guestSent", { address: () => <bdi className="font-semibold">{email}</bdi> })}</p>
      <button type="button" className="btn-quiet px-6" onClick={() => setEmail(null)}>
        {t("another")}
      </button>
    </div>
  );
}

function Member({ session }: { session: Session }) {
  const t = useTranslations("tickets");
  const [tickets, setTickets] = useState<Ticket[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const load = useCallback(async () => {
    try {
      setTickets(await api<Ticket[]>("/tickets/me"));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, []);
  useEffect(() => void load(), [load]);

  return (
    <div className="grid grid-cols-1 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_24rem]">
      <div className="grid grid-cols-1 gap-5">
        <TicketForm
          member
          onCreated={() => {
            setDone(`${t("sent")} ${t("memberSent")}`);
            void load();
          }}
          onEdit={() => setDone(null)}
        />
        <Success>{done}</Success>
      </div>
      <section aria-labelledby="riwayat-tiket" className="glass-panel p-3">
        <h2 id="riwayat-tiket" className="px-4 pt-3 pb-2">
          {t("history")}
        </h2>
        <FormError error={error} />
        {tickets === null && !error && <p className="p-4">{t("loading")}</p>}
        {tickets?.length === 0 && <p className="px-4 pb-4 text-zinc-500 dark:text-zinc-400">{t("empty")}</p>}
        {!!tickets?.length && (
          <div className="max-h-[34rem] overflow-y-auto">
            <TicketList tickets={tickets} selected={null} base="/help/tickets" />
          </div>
        )}
      </section>
    </div>
  );
}

/** Tanpa member, formulir ini juga meminta kontak tamu. */
function TicketForm({ member, onCreated, onEdit }: { member?: boolean; onCreated: (ticket: Ticket) => void; onEdit?: () => void }) {
  const t = useTranslations("tickets");
  const common = useTranslations("common");
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    setBusy(true);
    try {
      const ticket = await api<Ticket>("/tickets", { method: "POST", body: Object.fromEntries(new FormData(form)) });
      setError(null);
      form.reset();
      onCreated(ticket);
    } catch (err) {
      const apiErr = toApiError(err);
      if (member && apiErr.status === 401) setSession(null);
      setError(apiErr);
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} onChange={onEdit} aria-labelledby="judul-tiket" className="glass-panel grid grid-cols-1 gap-4 p-5 sm:grid-cols-2 sm:p-8">
      <h2 id="judul-tiket" className="sm:col-span-2">
        {t("newTitle")}
      </h2>
      {!member && (
        <>
          <label className="field sm:col-span-2">
            {common("fullName")}
            <input name="guest_name" required minLength={2} maxLength={100} autoComplete="name" className="glass-input" />
          </label>
          <label className="field">
            {common("email")}
            <input name="guest_email" type="email" required maxLength={160} autoComplete="email" dir="ltr" className="glass-input" />
            <span className="field-hint">{t("guestEmailHint")}</span>
          </label>
          <label className="field">
            {common("phone")}
            <input name="guest_phone" type="tel" required minLength={7} maxLength={20} autoComplete="tel" dir="ltr" placeholder="0812 3456 7890" className="glass-input" />
          </label>
        </>
      )}
      <label className="field">
        {t("subject")}
        <input name="subject" required minLength={5} maxLength={120} className="glass-input" />
      </label>
      <label className="field">
        {common("category")}
        <select name="category" className="glass-input">
          {CATEGORIES.map((c) => (
            <option key={c} value={c}>
              {t(`category-${c}`)}
            </option>
          ))}
        </select>
      </label>
      <label className="field sm:col-span-2">
        {t("message")}
        <textarea name="body" required maxLength={2000} rows={6} className="glass-input" />
        <span className="field-hint">{t("problemHint")}</span>
      </label>
      <div className="grid gap-4 sm:col-span-2">
        <FormError error={error} />
        <button className="btn justify-self-start" disabled={busy}>
          {t("send")}
        </button>
      </div>
    </form>
  );
}
