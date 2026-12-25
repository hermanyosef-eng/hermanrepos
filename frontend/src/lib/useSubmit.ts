"use client";

import { useState } from "react";
import { setSession, toApiError, type ApiError } from "./api";

/** Menjalankan aksi yang mengembalikan pesan sukses, sambil mengurus status sibuk dan error-nya. */
export function useSubmit(onDone: (message: string) => void) {
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  async function run(action: () => Promise<string>) {
    setBusy(true);
    setError(null);
    try {
      onDone(await action());
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    } finally {
      setBusy(false);
    }
  }
  return { error, busy, run };
}
