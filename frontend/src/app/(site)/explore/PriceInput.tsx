"use client";

import { useLayoutEffect, useRef, type ChangeEvent } from "react";
import { MAX_PRICE } from "@/lib/exploreFilters";
import { useFormat } from "@/lib/format";

interface Props {
  /** Simbol mata uang di depan angka. */
  symbol: string;
  label: string;
  /** Nol berarti kosong. */
  value: number;
  placeholder: string;
  /** id pesan peringatan, kalau nilainya bermasalah. */
  warningId?: string;
  onChange: (value: number) => void;
  /** Selesai mengetik: pindah dari kotaknya atau menekan Enter. */
  onCommit: () => void;
}

const digitsIn = (text: string) => text.replace(/\D/g, "");

/** Input harga yang menulis pemisah ribuan sendiri saat diketik. */
export function PriceInput({ symbol, label, value, placeholder, warningId, onChange, onCommit }: Props) {
  const f = useFormat();
  const input = useRef<HTMLInputElement>(null);
  // Jumlah angka di kanan kursor. Pemisah ribuan bisa bertambah atau hilang, jadi posisi kursor dihitung dari angkanya.
  const after = useRef<number | null>(null);
  const text = value ? f.number(value) : "";

  useLayoutEffect(() => {
    const el = input.current;
    if (!el || after.current === null) return;
    let at = text.length;
    while (at > 0 && digitsIn(text.slice(at)).length < after.current) at--;
    el.setSelectionRange(at, at);
    after.current = null;
  });

  function change({ target }: ChangeEvent<HTMLInputElement>) {
    after.current = digitsIn(target.value.slice(target.selectionStart ?? target.value.length)).length;
    onChange(Math.min(Number(digitsIn(target.value)), MAX_PRICE));
  }

  return (
    <label className="grid content-start gap-1.5">
      <span className="field-label">{label}</span>
      {/* Harga selalu dibaca dari kiri, juga di bahasa Arab. */}
      <span
        dir="ltr"
        className={`flex min-h-11 items-center gap-2 rounded-2xl bg-black/[0.04] px-4 transition-all duration-300 focus-within:ring-2 dark:bg-white/[0.07] ${
          warningId ? "ring-1 ring-danger focus-within:ring-danger dark:ring-danger-soft" : "focus-within:ring-brand"
        }`}
      >
        <span aria-hidden className="text-zinc-500 dark:text-zinc-400">
          {symbol}
        </span>
        <input
          ref={input}
          type="text"
          inputMode="numeric"
          autoComplete="off"
          value={text}
          placeholder={placeholder}
          aria-invalid={!!warningId}
          aria-describedby={warningId}
          onChange={change}
          onBlur={onCommit}
          onKeyDown={(e) => e.key === "Enter" && onCommit()}
          className="w-full min-w-0 bg-transparent font-semibold outline-none placeholder:font-normal placeholder:text-zinc-500 dark:placeholder:text-zinc-400"
        />
      </span>
    </label>
  );
}
