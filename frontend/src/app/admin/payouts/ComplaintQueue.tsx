"use client";

import { useCallback, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { ComplaintCard } from "@/components/ComplaintCard";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import type { Complaint } from "@/lib/complaints";
import { useAdminActions } from "@/lib/useAdminActions";

/** Admin menyetujui nominal yang disepakati, atau memutuskan yang diteruskan. 0 berarti tanpa pengembalian. */
export function ComplaintQueue() {
  const t = useTranslations("complaints");
  const [list, setList] = useState<Complaint[] | null>(null);
  const load = useCallback(async () => setList(await api<Complaint[]>("/admin/complaints")), []);
  const { error, run } = useAdminActions(load);

  function decide(c: Complaint, event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    void run(() => api(`/admin/complaints/${c.id}`, { method: "PATCH", body: { amount: Number(form.get("amount")), admin_note: String(form.get("note")) } }));
  }

  return (
    <div className="grid gap-3">
      <FormError error={error} />
      {list?.length === 0 && <p className="glass-panel p-5">{t("empty")}</p>}
      <ul className="grid gap-3">
        {list?.map((c) => (
          <ComplaintCard key={c.id} complaint={c}>
            {(c.status === "AGREED" || c.status === "ESCALATED") && (
              <form onSubmit={(event) => decide(c, event)} className="grid gap-3 sm:grid-cols-[10rem_1fr_auto] sm:items-end">
                <label className="field">
                  {t("refundAmount")}
                  <input type="number" name="amount" required min={0} max={c.max_amount} defaultValue={c.proposed_amount} className="glass-input" />
                </label>
                <label className="field">
                  {t("note")}
                  <input name="note" maxLength={1000} required={c.status === "ESCALATED"} className="glass-input" />
                </label>
                <button className="btn min-h-11">{t(c.status === "AGREED" ? "approve" : "decide")}</button>
              </form>
            )}
          </ComplaintCard>
        ))}
      </ul>
    </div>
  );
}
