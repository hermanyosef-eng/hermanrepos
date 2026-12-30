"use client";

import { useEffect, useRef, useState } from "react";
import { setSession, toApiError, type ApiError } from "./api";
import { upload } from "./upload";

export type UploadStatus = "waiting" | "uploading" | "processing" | "done" | "error";

export interface UploadItem<T> {
  id: number;
  file: File;
  status: UploadStatus;
  loaded: number;
  error: ApiError | null;
  result: T | null;
}

interface Options<T> {
  /** File yang ditolak di sini tampil gagal tanpa pernah dikirim. */
  check?: (file: File) => ApiError | null;
  /** Seperti check, tapi perlu membaca isi filenya dulu. */
  inspect?: (file: File) => Promise<ApiError | null>;
  /** Mengubah file tepat sebelum dikirim, misalnya mengecilkan foto. */
  prepare?: (file: File) => Promise<File>;
  onDone?: (result: T) => void;
}

/** Antrean upload: file langsung dikirim begitu dipilih, satu per satu. */
export function useUploads<T>(path: string, { check, inspect, prepare, onDone }: Options<T> = {}) {
  const [items, setItems] = useState<UploadItem<T>[]>([]);
  const jobs = useRef(new Map<number, AbortController>());
  const queue = useRef(Promise.resolve());
  const lastId = useRef(0);
  const latest = useRef(onDone);
  useEffect(() => {
    latest.current = onDone;
  });
  useEffect(() => {
    const running = jobs.current;
    return () => running.forEach((job) => job.abort());
  }, []);

  const patch = (id: number, change: Partial<UploadItem<T>>) => setItems((all) => all.map((i) => (i.id === id ? { ...i, ...change } : i)));

  function start(id: number, file: File) {
    const job = new AbortController();
    jobs.current.set(id, job);
    queue.current = queue.current.then(async () => {
      if (job.signal.aborted) return;
      try {
        const rejected = await inspect?.(file);
        if (job.signal.aborted) return;
        if (rejected) throw rejected;
        patch(id, { status: "uploading" });
        const sent = prepare ? await prepare(file) : file;
        const result = await upload<T>(path, {
          file: sent,
          signal: job.signal,
          // Progress ditampilkan terhadap ukuran file yang dipilih user.
          onProgress: (loaded) => patch(id, { loaded: Math.round((loaded / sent.size) * file.size), status: loaded >= sent.size ? "processing" : "uploading" }),
        });
        patch(id, { status: "done", loaded: file.size, result });
        latest.current?.(result);
      } catch (err) {
        if (job.signal.aborted) return;
        const error = toApiError(err);
        if (error.status === 401) setSession(null);
        patch(id, { status: "error", error });
      } finally {
        jobs.current.delete(id);
      }
    });
  }

  function add(files: File[]) {
    const added = files.map((file): UploadItem<T> => {
      const error = check?.(file) ?? null;
      return { id: ++lastId.current, file, status: error ? "error" : "waiting", loaded: 0, error, result: null };
    });
    setItems((all) => [...all, ...added]);
    added.filter((i) => !i.error).forEach((i) => start(i.id, i.file));
  }

  function retry(id: number) {
    const item = items.find((i) => i.id === id);
    if (!item) return;
    patch(id, { status: "waiting", loaded: 0, error: null });
    start(id, item.file);
  }

  /** Membatalkan yang sedang berjalan, atau membuang yang sudah selesai atau gagal. */
  function remove(id: number) {
    jobs.current.get(id)?.abort();
    setItems((all) => all.filter((i) => i.id !== id));
  }

  function clear() {
    jobs.current.forEach((job) => job.abort());
    setItems([]);
  }

  return {
    items,
    add,
    retry,
    remove,
    clear,
    busy: items.some((i) => i.status === "waiting" || i.status === "uploading" || i.status === "processing"),
    failed: items.filter((i) => i.status === "error").length,
    results: items.flatMap((i) => (i.result ? [i.result] : [])),
  };
}

export type Uploads<T> = ReturnType<typeof useUploads<T>>;
