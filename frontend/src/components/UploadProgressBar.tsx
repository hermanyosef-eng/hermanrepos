"use client";

import { RotateCw, X } from "lucide-react";
import type { ReactNode } from "react";
import { useTranslations } from "next-intl";
import type { ApiError } from "@/lib/api";
import { useErrorText } from "@/lib/errorText";
import { useFormat } from "@/lib/format";
import type { UploadItem, Uploads, UploadStatus } from "@/lib/useUploads";

interface Props {
  name: string;
  /** Ukuran file dalam byte. */
  size: number;
  loaded: number;
  status: UploadStatus;
  error?: ApiError | null;
  /** Gambar kecil di awal baris. */
  thumb?: ReactNode;
  onRetry?: () => void;
  onRemove?: () => void;
}

const FILL: Record<UploadStatus, string> = {
  waiting: "bg-brand",
  uploading: "bg-brand",
  processing: "bg-brand animate-pulse motion-reduce:animate-none",
  done: "bg-emerald-600 dark:bg-emerald-400",
  error: "bg-danger dark:bg-danger-soft",
};
const ACTION = "grid size-10 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10";

export function UploadProgressBar({ name, size, loaded, status, error, thumb, onRetry, onRemove }: Props) {
  const t = useTranslations("upload");
  const common = useTranslations("common");
  const errorText = useErrorText();
  const f = useFormat();
  // Dibulatkan ke bawah, supaya 100% baru tampil setelah semuanya terkirim.
  const percent = status === "done" ? 100 : size > 0 ? Math.min(100, Math.floor((loaded / size) * 100)) : 0;
  return (
    <div className={`glass-panel flex items-center gap-3 rounded-full py-2.5 pe-2 ${thumb ? "ps-2.5" : "ps-6"}`}>
      {thumb}
      <div className="min-w-0 flex-1">
        <div className="flex items-baseline justify-between gap-3 text-sm font-semibold">
          <span className="truncate" dir="auto">
            {name}
          </span>
          <span className="shrink-0 tabular-nums">{f.percent(percent)}</span>
        </div>
        <div
          role="progressbar"
          aria-label={name}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
          className="my-1.5 h-1.5 overflow-hidden rounded-full bg-zinc-900/10 dark:bg-white/15"
        >
          <div className={`h-full rounded-full transition-[width,background-color] duration-300 ease-out ${FILL[status]}`} style={{ width: `${percent}%` }} />
        </div>
        <div className="flex flex-wrap justify-between gap-x-3 text-xs text-zinc-600 dark:text-zinc-300">
          <span aria-live="polite" className={status === "error" ? "text-rose-700 dark:text-rose-300" : ""}>
            <span className="font-semibold">{t(status)}</span>
            {error && `: ${errorText.message(error)}`}
          </span>
          <span className="tabular-nums">{t("sizes", { loaded: f.fileSize(status === "done" ? size : loaded, size), total: f.fileSize(size) })}</span>
        </div>
      </div>
      <div className="flex shrink-0">
        {status === "error" && onRetry && (
          <button type="button" className={ACTION} aria-label={t("retry", { name })} title={t("retry", { name })} onClick={onRetry}>
            <RotateCw className="size-5" strokeWidth={1.5} aria-hidden />
          </button>
        )}
        {onRemove && (
          <button
            type="button"
            className={ACTION}
            aria-label={status === "done" || status === "error" ? common("deleteItem", { name }) : t("cancel", { name })}
            onClick={onRemove}
          >
            <X className="size-5" strokeWidth={1.5} aria-hidden />
          </button>
        )}
      </div>
    </div>
  );
}

/** Baris untuk satu file dari useUploads. */
export function UploadRow<T>({ item, uploads, thumb }: { item: UploadItem<T>; uploads: Uploads<T>; thumb?: ReactNode }) {
  // File yang tipe atau ukurannya ditolak akan ditolak lagi, jadi tidak ada gunanya dicoba ulang.
  const final = item.error !== null && [400, 413, 415].includes(item.error.status);
  return (
    <UploadProgressBar
      name={item.file.name}
      size={item.file.size}
      loaded={item.loaded}
      status={item.status}
      error={item.error}
      thumb={thumb}
      onRetry={final ? undefined : () => uploads.retry(item.id)}
      onRemove={() => uploads.remove(item.id)}
    />
  );
}
