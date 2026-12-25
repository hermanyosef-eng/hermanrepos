"use client";

import { useCallback, useEffect, useState } from "react";
import { api, setSession, toApiError, type ApiError } from "./api";

/** Memuat data halaman admin, dan memuatnya ulang setelah setiap aksi. load harus stabil (useCallback). */
export function useAdminActions(token: string, load: () => Promise<void>) {
  const [error, setError] = useState<ApiError | null>(null);

  const run = useCallback(
    async (action?: () => Promise<unknown>) => {
      try {
        await action?.();
        await load();
        setError(null);
        return true;
      } catch (err) {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
        return false;
      }
    },
    [load],
  );
  useEffect(() => void run(), [run]);

  const send = (method: "POST" | "PUT" | "PATCH" | "DELETE", path: string, body?: unknown) => run(() => api(path, { method, token, body }));
  return { error, run, send };
}
