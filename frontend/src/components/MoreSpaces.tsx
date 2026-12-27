"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { apiPage } from "@/lib/api";
import type { Space } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { FormError } from "./FormError";

interface Props {
  /** Pencarian yang halaman pertamanya sudah tampil. Pasang key={query} supaya pencarian baru mulai dari awal. */
  query: string;
  shown: number;
  total: number;
  onLoaded: (spaces: Space[]) => void;
}

/** Tombol untuk halaman hasil berikutnya. Hilang setelah semuanya tampil. */
export function MoreSpaces({ query, shown, total, onLoaded }: Props) {
  const t = useTranslations("explore");
  const [page, setPage] = useState(1);
  const [done, setDone] = useState(false);
  const { error, busy, run } = useSubmit(() => undefined);
  const mounted = useRef(true);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false; // Pencariannya sudah berganti, jadi hasil yang terlambat dibuang.
    };
  }, []);
  if (done || shown >= total) return null;
  const load = () =>
    void run(async () => {
      const { items } = await apiPage<Space>(`/spaces?${query}${query && "&"}page=${page + 1}`);
      if (!mounted.current) return "";
      setPage(page + 1);
      setDone(items.length === 0);
      onLoaded(items);
      return "";
    });
  return (
    <div className="mt-6 grid justify-items-center gap-3">
      <button type="button" className="btn-quiet min-h-11 px-6" disabled={busy} aria-busy={busy} onClick={load}>
        {t("more")}
      </button>
      <FormError error={error} />
    </div>
  );
}

/** Space baru bisa menggeser isi halaman, jadi yang sudah tampil tidak dimasukkan lagi. */
export const appendSpaces = (shown: Space[], next: Space[]) => [...shown, ...next.filter((n) => !shown.some((s) => s.id === n.id))];
