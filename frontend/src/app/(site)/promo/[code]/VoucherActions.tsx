"use client";

import { Bookmark, BookmarkCheck, Copy } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import type { Promo } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";

/** Kode voucher dengan tombol salin, dan tombol simpan untuk customer. */
export function VoucherActions({ code }: { code: string }) {
  const t = useTranslations("promo");
  const session = useSession();
  const customer = session?.user.role === "customer";
  const [saved, setSaved] = useState(false);
  const [copied, setCopied] = useState(false);
  const { error, busy, run } = useSubmit(() => setSaved((was) => !was));

  useEffect(() => {
    if (!customer) return;
    api<Promo[]>("/vouchers/saved")
      .then((list) => setSaved(list.some((p) => p.code === code)))
      .catch(() => {});
  }, [customer, code]);

  const toggle = () =>
    void run(async () => {
      await api(`/vouchers/saved/${encodeURIComponent(code)}`, { method: saved ? "DELETE" : "PUT" });
      return "";
    });
  const Icon = saved ? BookmarkCheck : Bookmark;

  return (
    <div className="grid gap-3">
      <p className="field-label">{t("code")}</p>
      <div className="flex flex-wrap items-center gap-2">
        <bdi className="rounded-2xl border border-dashed border-zinc-500/60 px-4 py-2 text-xl font-semibold tracking-wide">{code}</bdi>
        <button type="button" className="btn-quiet min-h-11 gap-2 px-4" onClick={() => void navigator.clipboard?.writeText(code).then(() => setCopied(true))}>
          <Copy className="size-5" strokeWidth={1.5} aria-hidden />
          <span aria-live="polite">{t(copied ? "copied" : "copy")}</span>
        </button>
        {customer && (
          <button type="button" aria-pressed={saved} disabled={busy} className="btn min-h-11 gap-2 px-5" onClick={toggle}>
            <Icon className="size-5" strokeWidth={1.75} aria-hidden />
            {t(saved ? "saved" : "save")}
          </button>
        )}
        {session === null && (
          <Link href={`/auth?next=${encodeURIComponent(`/promo/${code}`)}`} className="btn min-h-11 px-5">
            {t("signInToSave")}
          </Link>
        )}
      </div>
      <FormError error={error} />
    </div>
  );
}
