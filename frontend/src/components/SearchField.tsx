"use client";

import { Search } from "lucide-react";
import { useEffect, useState } from "react";

const DEBOUNCE_MS = 200;

interface Props {
  label: string;
  placeholder: string;
  /** Dipanggil setelah pengunjung berhenti mengetik sebentar. Harus stabil. */
  onSearch: (query: string) => void;
}

export function SearchField({ label, placeholder, onSearch }: Props) {
  const [typed, setTyped] = useState("");
  useEffect(() => {
    const timer = setTimeout(() => onSearch(typed.trim()), DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [typed, onSearch]);
  return (
    <label role="search" className="glass-pill flex items-center gap-3 px-6 has-focus-visible:outline-2 has-focus-visible:outline-brand">
      <Search strokeWidth={1.5} className="size-6 shrink-0" aria-hidden />
      <span className="sr-only">{label}</span>
      <input
        type="search"
        value={typed}
        maxLength={100}
        onChange={(e) => setTyped(e.target.value)}
        placeholder={placeholder}
        className="w-full min-w-0 bg-transparent py-5 text-lg text-ellipsis outline-none placeholder:text-zinc-500 dark:placeholder:text-zinc-400"
      />
    </label>
  );
}
