"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { ConfirmModal } from "@/components/ConfirmModal";
import { api } from "@/lib/api";
import type { Analytics, Space } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** Konfirmasi sebelum space dijeda, dengan jumlah booking lunas yang tetap harus dilayani. */
export function PauseModal({ space: s, onClose, onPaused }: { space: Space; onClose: () => void; onPaused: () => Promise<void> }) {
  const t = useTranslations("spaces");
  // null selama belum diketahui. Jeda tetap bisa dilanjutkan kalau jumlahnya gagal dimuat.
  const [active, setActive] = useState<number | null>(null);
  const { error, busy, run } = useSubmit(onClose);
  useEffect(() => {
    let gone = false;
    api<Analytics>("/owner/analytics")
      .then((a) => !gone && setActive(a.spaces.find((x) => x.space_id === s.id)?.active_bookings ?? 0))
      .catch(() => undefined);
    return () => {
      gone = true;
    };
  }, [s.id]);
  const pause = () =>
    void run(async () => {
      await api(`/provider/spaces/${s.id}/pause`, { method: "PUT", body: { is_paused: true } });
      await onPaused();
      return "";
    });
  return (
    <ConfirmModal title={t("pauseTitle", { title: s.title })} confirm={t("pauseConfirm")} busy={busy} error={error} onConfirm={pause} onClose={onClose}>
      <p>{t("pauseBody")}</p>
      <p aria-live="polite" className="rounded-2xl bg-zinc-900/[0.05] p-4 font-semibold dark:bg-white/10">
        {active === null ? t("pauseExisting") : t("pauseActive", { count: active })}
      </p>
    </ConfirmModal>
  );
}
