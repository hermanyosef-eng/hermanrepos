"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { HourPackage, Room } from "@/lib/types";

const DAYS = [1, 2, 3, 4, 5, 6, 0];
const HOURS = Array.from({ length: 25 }, (_, h) => h);

export function PackagesButton({ room }: { room: Room }) {
  const t = useTranslations("packages");
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" className="btn-quiet" onClick={() => setOpen(true)}>
        {t("title")}
      </button>
      {open && (
        <Modal title={`${t("title")}: ${room.name}`} onClose={() => setOpen(false)}>
          <Manager room={room} />
        </Modal>
      )}
    </>
  );
}

function Manager({ room }: { room: Room }) {
  const t = useTranslations("packages");
  const locale = useLocale();
  const f = useFormat();
  const [list, setList] = useState<HourPackage[]>([]);
  const [days, setDays] = useState(DAYS);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const dayName = (d: number) => new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" }).format(new Date(Date.UTC(1970, 0, 4 + d)));

  const load = useCallback(async () => {
    const all = await api<HourPackage[]>("/owner/packages");
    setList((Array.isArray(all) ? all : []).filter((p) => p.room_id === room.id));
  }, [room.id]);
  useEffect(() => {
    load().catch((err: unknown) => setError(toApiError(err)));
  }, [load]);

  async function send(work: () => Promise<unknown>) {
    setBusy(true);
    setError(null);
    try {
      await work();
      await load();
      return true;
    } catch (err) {
      setError(toApiError(err));
      return false;
    } finally {
      setBusy(false);
    }
  }

  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const target = e.currentTarget;
    const form = new FormData(target);
    const n = (name: string) => Number(form.get(name));
    const body = { space_id: room.space_id, room_id: room.id, name: form.get("name"), hours: n("hours"), price: n("price"), valid_days: n("valid_days"), days, from_hour: n("from_hour"), to_hour: n("to_hour") };
    if (await send(() => api("/owner/packages", { method: "POST", body }))) target.reset();
  }

  const number = (name: "hours" | "price" | "valid_days", label: string, min: number, max: number, value?: number) => (
    <label className="field">
      {label}
      <input name={name} type="number" required min={min} max={max} defaultValue={value} className="glass-input min-w-0" />
    </label>
  );
  const clock = (name: "from_hour" | "to_hour", label: string, value: number) => (
    <label className="field">
      {label}
      <select name={name} defaultValue={value} className="glass-input">
        {HOURS.map((h) => (
          <option key={h} value={h}>
            {String(h).padStart(2, "0")}.00
          </option>
        ))}
      </select>
    </label>
  );

  return (
    <div className="grid gap-4">
      {list.length > 0 && (
        <ul className="grid gap-2">
          {list.map((p) => (
            <li key={p.id} className="flex flex-wrap items-center justify-between gap-2">
              <p className="min-w-0 wrap-anywhere">
                <span dir="auto" className="block font-semibold">{p.name}</span>
                <span className="block text-sm">{t("offer", { hours: p.hours, price: f.money(p.price, p.currency), days: p.valid_days })}</span>
              </p>
              <button type="button" className="btn-quiet min-h-11" disabled={busy} onClick={() => void send(() => api(`/owner/packages/${p.id}`, { method: "PATCH", body: { is_active: !p.is_active } }))}>
                {t(p.is_active ? "stop" : "resume")}
              </button>
            </li>
          ))}
        </ul>
      )}
      <form onSubmit={(e) => void create(e)} className="grid gap-3 border-t border-zinc-900/10 pt-4 dark:border-white/10">
        <label className="field">
          {t("name")}
          <input name="name" required minLength={2} maxLength={120} dir="auto" className="glass-input" />
        </label>
        <div className="grid grid-cols-3 gap-2">
          {number("hours", t("hours"), 2, 500, 10)}
          {number("price", t("price"), 1, 1_000_000_000)}
          {number("valid_days", t("validDays"), 1, 730, 90)}
        </div>
        <fieldset className="flex flex-wrap gap-x-3">
          <legend className="field-label">{t("days")}</legend>
          {DAYS.map((d) => (
            <label key={d} className="flex min-h-11 items-center gap-1.5">
              <input type="checkbox" className="size-5" checked={days.includes(d)} onChange={(e) => setDays((all) => (e.target.checked ? [...all, d] : all.filter((x) => x !== d)))} />
              {dayName(d)}
            </label>
          ))}
        </fieldset>
        <div className="grid grid-cols-2 gap-2">
          {clock("from_hour", t("from"), 0)}
          {clock("to_hour", t("to"), 24)}
        </div>
        <p className="text-sm">{t("ownerNote")}</p>
        <FormError error={error} />
        <button className="btn" disabled={busy || days.length === 0}>
          {t("create")}
        </button>
      </form>
    </div>
  );
}
