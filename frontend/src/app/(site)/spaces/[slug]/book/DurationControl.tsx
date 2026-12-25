"use client";

import { useTranslations } from "next-intl";

interface Props {
  options: number[];
  value: number;
  onChange: (hours: number) => void;
}

/** Segmented control ala iOS: latar pilihan bergeser ke durasi yang dipilih. */
export function DurationControl({ options, value, onChange }: Props) {
  const t = useTranslations("booking");
  return (
    <fieldset className="min-w-0">
      <legend className="field-label">
        {t("duration")} <span className="sm:hidden">{t("durationUnit")}</span>
      </legend>
      <div className="relative mt-3 flex rounded-full bg-zinc-900/[0.06] p-1 dark:bg-white/10">
        <div className="absolute inset-1" aria-hidden>
          <div
            className="absolute inset-y-0 rounded-full bg-white shadow-[0_2px_8px_rgba(0,0,0,0.12)] transition-[inset-inline-start] duration-300 ease-[cubic-bezier(0.32,0.72,0,1)] dark:bg-zinc-600"
            style={{ width: `${100 / options.length}%`, insetInlineStart: `${(options.indexOf(value) * 100) / options.length}%` }}
          />
        </div>
        {options.map((h) => (
          <label
            key={h}
            className="relative grid h-11 flex-1 cursor-pointer place-items-center rounded-full font-semibold whitespace-nowrap has-focus-visible:outline-2 has-focus-visible:outline-brand"
          >
            <input type="radio" name="booking-duration" value={h} checked={h === value} onChange={() => onChange(h)} className="absolute inset-0 opacity-0" />
            <span>{t.rich("durationOption", { count: h, unit: (text) => <span className="max-sm:sr-only">{text}</span> })}</span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
