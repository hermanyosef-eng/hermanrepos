"use client";

import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useSubmit } from "@/lib/useSubmit";
import { FormError } from "./FormError";

/** Tombol setuju dan tolak untuk satu permintaan pembatalan. */
export function CancelResponse({ id, label, token, onDone }: { id: string; label: string; token: string; onDone: (message: string) => void }) {
  const t = useTranslations("cancellation");
  const { error, busy, run } = useSubmit(onDone);
  const respond = (action: "approve" | "reject") =>
    void run(async () => {
      await api(`/cancellations/${id}/respond`, { method: "POST", token, body: { action } });
      return action === "approve" ? t("approved", { space: label }) : t("declined", { space: label });
    });
  return (
    <div className="grid gap-3">
      <div className="flex flex-wrap gap-2">
        <button type="button" className="btn px-5 py-2" disabled={busy} aria-label={t("approveAria", { space: label })} onClick={() => respond("approve")}>
          {t("approve")}
        </button>
        <button type="button" className="btn-quiet" disabled={busy} aria-label={t("declineAria", { space: label })} onClick={() => respond("reject")}>
          {t("decline")}
        </button>
      </div>
      <FormError error={error} />
    </div>
  );
}
