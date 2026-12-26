"use client";

import { useEffect, useState } from "react";
import { toApiError, type ApiError } from "./api";
import { getCategories } from "./categories";
import type { Category } from "./types";

/** Kategori aktif untuk formulir. categories null selama masih dimuat. */
export function useCategories() {
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    getCategories().then(setCategories, (err: unknown) => setError(toApiError(err)));
  }, []);
  return { categories, error };
}
