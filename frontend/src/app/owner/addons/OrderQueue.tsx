"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { ConfirmModal } from "@/components/ConfirmModal";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { OwnerOrder } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";

/** Pesanan tambahan yang sudah dibayar, yang belum dilayani lebih dulu. */
export function OrderQueue() {
  const t = useTranslations("orders");
  const f = useFormat();
  const [orders, setOrders] = useState<OwnerOrder[]>([]);
  const [rejecting, setRejecting] = useState<OwnerOrder | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    const list = await api<OwnerOrder[]>("/owner/orders");
    setOrders(Array.isArray(list) ? list : []);
  }, []);
  const { error, send } = useAdminActions(load);
  const items = (o: OwnerOrder) => o.lines.map((l) => `${l.name} × ${l.quantity}`).join(", ");

  async function act(o: OwnerOrder, action: "serve" | "reject") {
    setBusy(true);
    await send("POST", `/owner/orders/${o.id}/${action}`);
    setBusy(false);
    setRejecting(null);
  }

  return (
    <section className="grid gap-3">
      <h2>{t("queue")}</h2>
      <FormError error={error} />
      {orders.length === 0 && <p className="text-zinc-600 dark:text-zinc-300">{t("queueEmpty")}</p>}
      <ul className="grid gap-3">
        {orders.map((o) => (
          <li key={o.id} className="glass-panel flex flex-wrap items-center justify-between gap-3 p-4">
            <div className="min-w-0">
              <p dir="auto" className="wrap-anywhere font-semibold">{items(o)}</p>
              <p className="text-sm text-zinc-600 dark:text-zinc-300">
                <span dir="auto">{o.space_title}</span> · <bdi>{f.localTime(o.start_time, o.timezone)}</bdi> · <bdi>{f.money(o.total, o.currency)}</bdi>
              </p>
            </div>
            {o.served_at ? (
              <span className="font-semibold">{t("served")}</span>
            ) : (
              <div className="flex gap-2">
                <button type="button" className="btn min-h-11" disabled={busy} onClick={() => void act(o, "serve")}>
                  {t("serve")}
                </button>
                <button type="button" className="btn-quiet min-h-11" disabled={busy} onClick={() => setRejecting(o)}>
                  {t("reject")}
                </button>
              </div>
            )}
          </li>
        ))}
      </ul>
      {rejecting && (
        <ConfirmModal title={t("rejectTitle")} confirm={t("reject")} dismiss={t("keep")} danger busy={busy} error={error} onClose={() => setRejecting(null)} onConfirm={() => void act(rejecting, "reject")}>
          <p>{t("rejectBody", { items: items(rejecting), amount: f.money(rejecting.total, rejecting.currency) })}</p>
        </ConfirmModal>
      )}
    </section>
  );
}
