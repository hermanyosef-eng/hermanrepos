"use client";

import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { ComplaintCard } from "@/components/ComplaintCard";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { Complaint } from "@/lib/complaints";
import { useSession } from "@/lib/useSession";

export function Complaints() {
  const t = useTranslations("complaints");
  const session = useSession();
  const [list, setList] = useState<Complaint[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    try {
      setList(await api<Complaint[]>("/complaints"));
    } catch (err) {
      setError(toApiError(err));
    }
  }, []);
  useEffect(() => {
    if (session) void load();
  }, [session, load]);

  async function reply(c: Complaint, action: string, extra: { amount?: number; note?: string } = {}) {
    setBusy(true);
    setError(null);
    try {
      await api(`/complaints/${c.id}/respond`, { method: "POST", body: { action, ...extra } });
    } catch (err) {
      setError(toApiError(err));
    }
    await load();
    setBusy(false);
  }

  function counter(c: Complaint, event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    void reply(c, "COUNTER", { amount: Number(form.get("amount")), note: String(form.get("note")) });
  }

  return (
    <div className="mx-auto grid w-full max-w-3xl gap-4 py-4">
      <h1>{t("title")}</h1>
      <p className="text-sm">{t("intro")}</p>
      <FormError error={error} />
      {session === null && (
        <Link href="/auth?next=/complaints" className="btn justify-self-start">
          {t("signIn")}
        </Link>
      )}
      {list?.length === 0 && <p className="glass-panel p-5">{t("empty")}</p>}
      <ul className="grid gap-3">
        {list?.map((c) => (
          <ComplaintCard key={c.id} complaint={c}>
            {c.status === "OPEN" && (
              <>
                <form onSubmit={(event) => counter(c, event)} className="grid gap-3 sm:grid-cols-[10rem_1fr_auto] sm:items-end">
                  <label className="field">
                    {t("amount")}
                    <input type="number" name="amount" required min={1} max={c.max_amount} className="glass-input" />
                  </label>
                  <label className="field">
                    {t("note")}
                    <input name="note" maxLength={1000} className="glass-input" />
                  </label>
                  <button className="btn-quiet min-h-11" disabled={busy}>
                    {t("counter")}
                  </button>
                </form>
                <div className="flex flex-wrap gap-2">
                  {c.proposed_by !== c.role && (
                    <button type="button" className="btn min-h-11" disabled={busy} onClick={() => reply(c, "ACCEPT")}>
                      {t("accept")}
                    </button>
                  )}
                  <button type="button" className="btn-quiet min-h-11" disabled={busy} onClick={() => reply(c, "ESCALATE")}>
                    {t("escalate")}
                  </button>
                </div>
              </>
            )}
            {c.role === "customer" && ["OPEN", "AGREED", "ESCALATED"].includes(c.status) && (
              <button type="button" className="btn-quiet min-h-11 justify-self-start" disabled={busy} onClick={() => reply(c, "WITHDRAW")}>
                {t("withdraw")}
              </button>
            )}
          </ComplaintCard>
        ))}
      </ul>
    </div>
  );
}
