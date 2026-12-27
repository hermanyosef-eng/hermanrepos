"use client";

import { Copy, Download, Printer } from "lucide-react";
import { notFound } from "next/navigation";
import { QRCodeCanvas } from "qrcode.react";
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { createPortal } from "react-dom";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { PinInput } from "@/components/PinInput";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { CheckinSettings as Settings } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { useOwner } from "../../../OwnerShell";
import { drawPoster } from "./poster";

/** Poster QR untuk customer dan portal staf, untuk satu space. */
export function CheckinSettings({ id }: { id: string }) {
  const t = useTranslations("webCheckin");
  const signedIn = !!useSession();
  const [settings, setSettings] = useState<Settings | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    if (!signedIn) return;
    try {
      setSettings(await api<Settings>(`/owner/spaces/${id}/checkin-settings`));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [signedIn, id]);
  useEffect(() => void load(), [load]);

  if (!signedIn) return null;
  if (error?.status === 404) notFound();
  return (
    <div className="grid grid-cols-1 gap-5">
      <FormError error={error} />
      {!settings && !error && <p role="status">{t("loading")}</p>}
      {settings && (
        <>
          <h2 dir="auto" className="px-1 wrap-anywhere">
            {settings.space_title}
          </h2>
          <div className="grid grid-cols-1 items-start gap-5 lg:grid-cols-2">
            <PosterCard settings={settings} />
            <StaffCard id={id} settings={settings} onChange={setSettings} />
          </div>
        </>
      )}
    </div>
  );
}

const loadImage = (src: string) =>
  new Promise<HTMLImageElement | null>((resolve) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null); // Poster tetap berguna tanpa logo.
    img.src = src;
  });

function PosterCard({ settings: s }: { settings: Settings }) {
  const t = useTranslations("webCheckin");
  const qr = useRef<HTMLCanvasElement>(null);
  const [printing, setPrinting] = useState("");
  const { error, busy, run } = useSubmit(() => undefined);

  const make = async () => {
    await document.fonts?.ready;
    const logo = await loadImage("/logo/lockinspace-logo-light.svg");
    return drawPoster({ qr: qr.current!, logo, heading: t("posterHeading"), space: s.space_title, steps: [t("posterStep1"), t("posterStep2")], url: s.customer_url });
  };
  const save = () =>
    void run(async () => {
      const link = document.createElement("a");
      link.href = await make();
      link.download = `poster-checkin-${s.checkin_code}.png`;
      link.click();
      return "";
    });
  const print = () =>
    void run(async () => {
      setPrinting(await make());
      return "";
    });

  return (
    <section aria-labelledby="poster-title" className="glass-panel grid grid-cols-1 gap-5 p-6 sm:p-8">
      <div>
        <h3 id="poster-title">{t("posterTitle")}</h3>
        <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("posterNote")}</p>
      </div>
      {/* Latar putih tetap ada di dark mode, supaya QR-nya terbaca kamera. */}
      <div className="justify-self-center rounded-3xl bg-white p-4">
        <QRCodeCanvas ref={qr} value={s.customer_url} size={760} level="M" marginSize={2} title={t("qrAlt", { space: s.space_title })} role="img" style={{ width: 240, height: 240 }} />
      </div>
      <LinkField label={t("customerLink")} url={s.customer_url} />
      <FormError error={error} />
      <div className="flex flex-wrap gap-3">
        <button type="button" className="btn gap-2" disabled={busy} onClick={print}>
          <Printer className="size-5" strokeWidth={1.75} aria-hidden />
          {t("print")}
        </button>
        <button type="button" className="btn-quiet min-h-11 gap-2 px-6" disabled={busy} onClick={save}>
          <Download className="size-5" strokeWidth={1.75} aria-hidden />
          {t("download")}
        </button>
      </div>
      {printing &&
        createPortal(
          <img
            src={printing}
            alt=""
            className="print-poster"
            onLoad={() => {
              window.print(); // Berhenti di sini sampai dialog cetaknya ditutup.
              setPrinting("");
            }}
          />,
          document.body,
        )}
    </section>
  );
}

function LinkField({ label, url }: { label: string; url: string }) {
  const t = useTranslations("webCheckin");
  const { toast } = useOwner();
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(url);
      toast(t("copied"));
    } catch {
      toast(t("copyManually")); // Browser menolak akses clipboard; link-nya tetap bisa disalin dari kotak.
    }
  };
  return (
    <div className="flex flex-wrap items-end gap-3">
      <label className="field min-w-0 flex-1 basis-60">
        {label}
        <input readOnly value={url} dir="ltr" onFocus={(e) => e.target.select()} className="glass-input" />
      </label>
      <button type="button" className="btn-quiet min-h-12 gap-2 px-5" aria-label={t("copyAria", { label })} onClick={() => void copy()}>
        <Copy className="size-4.5" strokeWidth={1.75} aria-hidden />
        {t("copy")}
      </button>
    </div>
  );
}

function StaffCard({ id, settings: s, onChange }: { id: string; settings: Settings; onChange: (s: Settings) => void }) {
  const t = useTranslations("webCheckin");
  const f = useFormat();
  const { toast } = useOwner();
  const [pin, setPin] = useState("");
  const { error, busy, run } = useSubmit(toast);
  const send = (body: { pin: string } | { disable: true }, message: string) =>
    void run(async () => {
      onChange(await api<Settings>(`/owner/spaces/${id}/staff-pin`, { method: "POST", body }));
      setPin("");
      return message;
    });
  const submit = (e: FormEvent) => {
    e.preventDefault();
    send({ pin }, t(s.staff_pin_set ? "pinReset" : "pinSaved"));
  };
  return (
    <section aria-labelledby="staff-title" className="glass-panel grid grid-cols-1 gap-5 p-6 sm:p-8">
      <div>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h3 id="staff-title">{t("staffTitle")}</h3>
          <span className={s.staff_pin_set ? "badge-success" : "badge"}>{t(s.staff_pin_set ? "staffOn" : "staffOff")}</span>
        </div>
        <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("staffNote")}</p>
      </div>
      <LinkField label={t("staffLink")} url={s.staff_url} />
      <form className="grid grid-cols-1 gap-4 border-t border-zinc-900/10 pt-5 dark:border-white/10" onSubmit={submit}>
        <PinInput label={t(s.staff_pin_set ? "newPin" : "setPin")} value={pin} onChange={setPin} />
        <p className="text-sm text-zinc-600 dark:text-zinc-300">
          {s.staff_pin_updated_at ? t("pinUpdated", { time: f.fullTime(s.staff_pin_updated_at) }) : t("pinHint")}
        </p>
        <FormError error={error} />
        <div className="flex flex-wrap gap-3">
          <button className="btn" disabled={busy || pin.length !== 6}>
            {t(s.staff_pin_set ? "resetPin" : "savePin")}
          </button>
          {s.staff_pin_set && (
            <button type="button" className="btn-quiet min-h-11 px-6" disabled={busy} onClick={() => send({ disable: true }, t("disabled"))}>
              {t("disable")}
            </button>
          )}
        </div>
      </form>
    </section>
  );
}
