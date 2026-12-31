"use client";

import { useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { baseURL } from "@/lib/api";
import type { Complaint } from "@/lib/complaints";
import { useFormat } from "@/lib/format";
import type { Currency } from "@/lib/money";

/** Bukti privat: diambil dengan sesi login setelah diminta, jadi video besar tidak diunduh otomatis. */
function Evidence({ path, label }: { path: string; label: string }) {
  const t = useTranslations("complaints");
  const [file, setFile] = useState<{ url: string; video: boolean } | null>(null);
  const [failed, setFailed] = useState(false);

  async function open() {
    setFailed(false);
    try {
      const res = await fetch(baseURL + path, { credentials: "include", cache: "no-store" });
      if (!res.ok) throw new Error(String(res.status));
      const blob = await res.blob();
      setFile({ url: URL.createObjectURL(blob), video: blob.type.startsWith("video/") });
    } catch {
      setFailed(true);
    }
  }

  if (!file)
    return (
      <button type="button" className="btn-quiet min-h-11" onClick={open}>
        {failed ? t("evidenceFailed") : label}
      </button>
    );
  return file.video ? (
    <video src={file.url} controls className="max-h-80 w-full rounded-2xl" />
  ) : (
    <a href={file.url} target="_blank" rel="noreferrer">
      <img src={file.url} alt={label} className="max-h-80 rounded-2xl object-contain" />
    </a>
  );
}

export function ComplaintCard({ complaint: c, children }: { complaint: Complaint; children?: ReactNode }) {
  const t = useTranslations("complaints");
  const f = useFormat();
  const money = (n: number) => f.money(n, c.currency as Currency);
  return (
    <li className="glass-panel grid gap-3 p-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p dir="auto" className="font-semibold wrap-anywhere">{c.space_title}</p>
        <span className="badge-info">{t(`status-${c.status}`)}</span>
      </div>
      <p dir="auto" className="text-sm wrap-anywhere whitespace-pre-line">{c.reason}</p>
      <p className="font-semibold">
        {c.status === "RESOLVED" || c.status === "REJECTED" ? t("decided", { amount: money(c.amount) }) : t("proposed", { amount: money(c.proposed_amount), by: t(`by-${c.proposed_by}`) })}
      </p>
      <div className="flex flex-wrap gap-2">
        {c.evidence.map((name, i) => (
          <Evidence key={name} path={`/complaints/${c.id}/evidence/${name}`} label={t("evidenceNumber", { number: i + 1 })} />
        ))}
      </div>
      <ul className="grid gap-1 text-sm">
        {c.history.map((h, i) => (
          <li key={i} dir="auto" className="wrap-anywhere">
            {t(`by-${h.by}`)} · {t(`action-${h.action}`)}
            {!!h.amount && ` · ${money(h.amount)}`}
            {h.note && ` · ${h.note}`}
          </li>
        ))}
      </ul>
      {children}
    </li>
  );
}
