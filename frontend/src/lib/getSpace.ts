import { notFound } from "next/navigation";
import { cache } from "react";
import { ApiError } from "./api";
import type { Space } from "./types";
import { visitorApi } from "./visitor";

/** Detail space untuk server component; hasilnya dipakai bersama oleh metadata dan halaman. */
export const getSpace = cache(async (slug: string) => {
  try {
    return await visitorApi<Space>(`/spaces/${encodeURIComponent(slug)}`);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) notFound();
    throw err;
  }
});
