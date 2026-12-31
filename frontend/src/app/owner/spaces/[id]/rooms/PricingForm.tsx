"use client";

import { useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import type { PriceRule, Room } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** Senin dulu; angkanya mengikuti backend (0 = Minggu). */
const DAYS = [1, 2, 3, 4, 5, 6, 0];
const HOURS = Array.from({ length: 25 }, (_, h) => h);
const clock = (h: number) => `${String(h).padStart(2, "0")}.00`;

export function PricingButton({ room, onSaved }: { room: Room; onSaved: (message: string) => void }) {
  const t = useTranslations("pricing");
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" className="btn-quiet" onClick={() => setOpen(true)}>
        {t("open")}
      </button>
      {open && (
        <Modal title={t("title", { name: room.name })} onClose={() => setOpen(false)}>
          <PricingForm
            room={room}
            onSaved={(message) => {
              setOpen(false);
              onSaved(message);
            }}
          />
        </Modal>
      )}
    </>
  );
}

function PricingForm({ room, onSaved }: { room: Room; onSaved: (message: string) => void }) {
  const t = useTranslations("pricing");
  const locale = useLocale();
  const [rules, setRules] = useState<PriceRule[]>(room.price_rules ?? []);
  const [lastMinute, setLastMinute] = useState(String(room.last_minute_percent || ""));
  const { error, busy, run } = useSubmit(onSaved);
  // 4 Januari 1970 adalah hari Minggu.
  const dayName = (d: number) => new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" }).format(new Date(Date.UTC(1970, 0, 4 + d)));
  const change = (index: number, patch: Partial<PriceRule>) => setRules((all) => all.map((r, i) => (i === index ? { ...r, ...patch } : r)));

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      await api(`/provider/rooms/${room.id}/pricing`, { method: "PUT", body: { price_rules: rules, last_minute_percent: Number(lastMinute) || 0 } });
      return t("saved", { name: room.name });
    });
  }

  const hour = (index: number, key: "from" | "to", value: number) => (
    <label className="field">
      {t(key)}
      <select className="glass-input" value={value} onChange={(e) => change(index, { [key]: Number(e.target.value) })}>
        {HOURS.map((h) => (
          <option key={h} value={h}>
            {clock(h)}
          </option>
        ))}
      </select>
    </label>
  );

  return (
    <form onSubmit={submit} className="grid gap-4">
      <p className="text-sm">{t("hint")}</p>
      {rules.map((rule, i) => (
        <fieldset key={i} className="grid gap-3 rounded-2xl border border-zinc-900/10 p-3 dark:border-white/10">
          <legend className="field-label px-1">{t("rule", { number: i + 1 })}</legend>
          <div className="flex flex-wrap gap-x-3">
            {DAYS.map((d) => (
              <label key={d} className="flex min-h-11 items-center gap-1.5">
                <input
                  type="checkbox"
                  className="size-5"
                  checked={rule.days.includes(d)}
                  onChange={(e) => change(i, { days: e.target.checked ? [...rule.days, d] : rule.days.filter((x) => x !== d) })}
                />
                {dayName(d)}
              </label>
            ))}
          </div>
          <div className="grid grid-cols-3 gap-2">
            {hour(i, "from", rule.from)}
            {hour(i, "to", rule.to)}
            <label className="field">
              {t("percent")}
              <input type="number" required min={-90} max={200} className="glass-input min-w-0" value={rule.percent || ""} onChange={(e) => change(i, { percent: Number(e.target.value) })} />
            </label>
          </div>
          <button type="button" className="btn-quiet w-fit" onClick={() => setRules((all) => all.filter((_, x) => x !== i))}>
            {t("remove")}
          </button>
        </fieldset>
      ))}
      <button type="button" className="btn-quiet w-fit" disabled={rules.length >= 20} onClick={() => setRules((all) => [...all, { days: [6, 0], from: 0, to: 24, percent: 20 }])}>
        {t("add")}
      </button>
      <label className="field">
        {t("lastMinute")}
        <input type="number" min={0} max={90} placeholder="0" className="glass-input" value={lastMinute} onChange={(e) => setLastMinute(e.target.value)} />
        <span className="text-sm font-normal normal-case text-zinc-600 dark:text-zinc-300">{t("lastMinuteHint")}</span>
      </label>
      <FormError error={error} />
      <button className="btn" disabled={busy}>
        {t("save")}
      </button>
    </form>
  );
}
