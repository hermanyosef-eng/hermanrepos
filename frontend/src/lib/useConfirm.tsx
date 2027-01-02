"use client";

import { useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { ConfirmModal } from "@/components/ConfirmModal";

/** Bertanya dulu sebelum aksi yang tidak bisa dibatalkan. Pasang dialog di mana saja dalam komponennya. */
export function useConfirm(): { ask: (label: string, action: () => unknown) => void; dialog: ReactNode } {
  const t = useTranslations("common");
  const [pending, setPending] = useState<{ label: string; action: () => unknown } | null>(null);
  const dialog = pending && (
    <ConfirmModal
      title={pending.label}
      confirm={pending.label}
      danger
      busy={false}
      error={null}
      onClose={() => setPending(null)}
      onConfirm={() => {
        setPending(null);
        void pending.action();
      }}
    >
      <p>{t("sure")}</p>
    </ConfirmModal>
  );
  return { ask: (label, action) => setPending({ label, action }), dialog };
}
