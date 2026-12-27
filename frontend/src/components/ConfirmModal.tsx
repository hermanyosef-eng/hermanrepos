"use client";

import type { ReactNode } from "react";
import { useTranslations } from "next-intl";
import type { ApiError } from "@/lib/api";
import { FormError } from "./FormError";
import { Modal } from "./Modal";

interface Props {
  title: string;
  confirm: string;
  /** Tulisan tombol batal, untuk pertanyaan yang isinya sendiri soal pembatalan. */
  dismiss?: string;
  danger?: boolean;
  busy: boolean;
  error: ApiError | null;
  onConfirm: () => void;
  onClose: () => void;
  children: ReactNode;
}

/** Pertanyaan sebelum aksi yang tidak bisa dibatalkan. */
export function ConfirmModal({ title, confirm, dismiss, danger, busy, error, onConfirm, onClose, children }: Props) {
  const t = useTranslations("common");
  return (
    <Modal title={title} onClose={onClose}>
      {children}
      <FormError error={error} />
      <div className="flex flex-wrap gap-3">
        <button type="button" className={danger ? "btn-danger" : "btn"} disabled={busy} onClick={onConfirm}>
          {confirm}
        </button>
        <button type="button" className="btn-quiet px-6" onClick={onClose}>
          {dismiss ?? t("cancel")}
        </button>
      </div>
    </Modal>
  );
}
