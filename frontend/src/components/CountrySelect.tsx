import { useLocale } from "next-intl";
import { useId, type ReactNode } from "react";
import { COUNTRIES, type Country } from "@/lib/address";

interface Props {
  label: string;
  value: Country;
  /** Tanpa ini negaranya terkunci. */
  onChange?: (country: Country) => void;
  className?: string;
  /** Keterangan di bawah dropdown. */
  children?: ReactNode;
}

export function CountrySelect({ label, value, onChange, className = "", children }: Props) {
  const hint = useId();
  const names = new Intl.DisplayNames([useLocale()], { type: "region" });
  return (
    <div className={`grid gap-1.5 ${className}`}>
      <label className="field">
        {label}
        <select
          aria-describedby={children ? hint : undefined}
          value={value}
          disabled={!onChange}
          onChange={(e) => onChange?.(COUNTRIES.find((c) => c === e.target.value) ?? value)}
          className="glass-input disabled:cursor-not-allowed disabled:opacity-70"
        >
          {COUNTRIES.map((c) => (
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
