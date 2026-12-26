"use client";

import { useEffect, useId, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { normalizePhone } from "@/lib/phone";
import { useCountry } from "./RegionConfig";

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
  const { phone } = useCountry(country);
  const wrong = !!country && !!value.trim() && value !== defaultValue && !normalizePhone(phone, value);
  const problem = wrong ? rules("phoneCountry", { a: phone.prefix.slice(1), b: "" }) : "";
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
          placeholder={phone.example}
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
