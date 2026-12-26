"use client";

import { useCallback, useEffect, useState } from "react";
import { api, setSession, toApiError, type ApiError } from "./api";
import type { Review, ReviewPage } from "./types";

/** Daftar ulasan yang dimuat per halaman dan disambung ke bawah. */
export function useReviews(path: string) {
  const [data, setData] = useState<{ list: Review[]; page: number; total: number; more: boolean } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(
    async (page: number) => {
      setBusy(true);
      try {
        const next = await api<ReviewPage>(`${path}?page=${page}`);
        setData((old) => {
          // Ulasan baru menggeser halaman, jadi yang sudah tampil bisa terkirim lagi.
          const kept = page === 1 ? [] : (old?.list ?? []);
          const known = new Set(kept.map((r) => r.id));
          return { list: [...kept, ...next.reviews.filter((r) => !known.has(r.id))], page, total: next.total, more: next.has_more };
        });
        setError(null);
      } catch (err) {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      } finally {
        setBusy(false);
      }
    },
    [path],
  );
  useEffect(() => void load(1), [load]);

  const replace = (review: Review) => setData((old) => old && { ...old, list: old.list.map((r) => (r.id === review.id ? review : r)) });
  return { reviews: data?.list ?? null, total: data?.total ?? 0, more: data?.more ?? false, error, busy, loadMore: () => void load((data?.page ?? 0) + 1), replace };
}
