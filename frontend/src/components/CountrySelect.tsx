import { useLocale } from "next-intl";
import { useId, type ReactNode } from "react";
import type { Country } from "@/lib/address";
import { useRegionConfig } from "./RegionConfig";

interface Props {
  label: string;
  value: Country;
  /** Tanpa ini negaranya terkunci. */
  onChange?: (country: Country) => void;
  className?: string;
  /** Keterangan di bawah dropdown. */
  children?: ReactNode;
}

/** Pilihan negara akun. Tidak tampil kalau deployment ini hanya melayani satu negara. */
export function CountrySelect({ label, value, onChange, className = "", children }: Props) {
  const hint = useId();
  const names = new Intl.DisplayNames([useLocale()], { type: "region" });
  const served = useRegionConfig().countries.map((c) => c.code);
  const countries = served.includes(value) ? served : [value, ...served]; // Data lama dari negara yang tidak lagi dilayani.
  if (countries.length === 1) return null;
  return (
    <div className={`grid gap-1.5 ${className}`}>
      <label className="field">
        {label}
        <select
          aria-describedby={children ? hint : undefined}
          value={value}
          disabled={!onChange}
          onChange={(e) => onChange?.(countries.find((c) => c === e.target.value) ?? value)}
          className="glass-input disabled:cursor-not-allowed disabled:opacity-70"
        >
          {countries.map((c) => (
            <option key={c} value={c}>
              {names.of(c)}
            </option>
          ))}
        </select>
      </label>
      {children && <div id={hint}>{children}</div>}
    </div>
  );
}
