"use client";

import { useEffect, useId, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { normalizePhone, PHONES } from "@/lib/phone";

interface Props {
  label: string;
  /** null: akunnya belum punya negara, jadi awalannya belum diperiksa. */
  country: Country | null;
  defaultValue?: string;
  required?: boolean;
  className?: string;
}

/** Nomor telepon yang awalannya langsung dicocokkan dengan negara akun. Nomor lama yang tidak diubah tidak dipersoalkan. */
export function PhoneInput({ label, country, defaultValue = "", required, className = "" }: Props) {
  const rules = useTranslations("rules");
  const [value, setValue] = useState(defaultValue);
  const input = useRef<HTMLInputElement>(null);
  const hintId = useId();
  const code = country && PHONES[country].code;
  const wrong = !!country && !!value.trim() && value !== defaultValue && !normalizePhone(country, value);
  const problem = wrong && code ? rules("phoneCountry", { a: code, b: "" }) : "";
  // Browser menahan formulirnya selama nomornya salah.
  useEffect(() => input.current?.setCustomValidity(problem), [problem]);
  return (
    <div className={`grid content-start gap-1.5 ${className}`}>
      <label className="field">
        {label}
        <input
          ref={input}
          name="phone"
          type="tel"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          required={required}
          minLength={7}
          maxLength={20}
          placeholder={PHONES[country ?? "ID"].example}
          autoComplete="tel"
          dir="ltr"
          aria-invalid={wrong}
          aria-describedby={problem ? hintId : undefined}
          className="glass-input rtl:text-end"
        />
      </label>
      {problem && (
        <p id={hintId} role="alert" className="text-sm text-rose-700 dark:text-rose-300">
          {problem}
        </p>
      )}
    </div>
  );
}
