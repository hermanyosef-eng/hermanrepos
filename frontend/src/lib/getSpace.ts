import { notFound } from "next/navigation";
import { cache } from "react";
import { api, ApiError } from "./api";
import type { Space } from "./types";

/** Detail space untuk server component; hasilnya dipakai bersama oleh metadata dan halaman. */
export const getSpace = cache(async (slug: string) => {
  try {
    return await api<Space>(`/spaces/${encodeURIComponent(slug)}`);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) notFound();
    throw err;
  }
});
