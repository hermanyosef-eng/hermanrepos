"use client";

import { useEffect, useState } from "react";
import type { Uploads } from "@/lib/useUploads";
import { UploadRow } from "./UploadProgressBar";

interface Props<T> {
  label: string;
  hint: string;
  accept: string;
  multiple?: boolean;
  /** Batas jumlah file saat multiple. Yang lebih dari ini diabaikan, dan tombolnya mati setelah penuh. */
  max?: number;
  uploads: Uploads<T>;
}

/** Pilih file; upload langsung berjalan dan progress-nya tampil di bawah. */
export function MediaPicker<T>({ label, hint, accept, multiple = false, max = Infinity, uploads }: Props<T>) {
  const full = multiple && uploads.items.length >= max;

  function pick(list: FileList | null) {
    const picked = Array.from(list ?? []);
    if (picked.length === 0) return;
    if (!multiple) {
      uploads.clear();
      return uploads.add(picked.slice(0, 1));
    }
    const known = new Set(uploads.items.map(({ file }) => file.name + file.size));
    uploads.add(picked.filter((f) => !known.has(f.name + f.size)).slice(0, max - uploads.items.length));
  }

  return (
    <div className="grid grid-cols-1 gap-2">
      <label className="grid cursor-pointer has-disabled:pointer-events-none has-disabled:opacity-50 gap-1 rounded-2xl border border-dashed border-zinc-500/60 bg-zinc-900/[0.04] p-5 hover:border-brand dark:bg-white/5 transition-all duration-300 active:scale-[0.98] has-focus-visible:outline-3">
        <span className="font-semibold">{label}</span>
        <span className="text-sm">{hint}</span>
        <input
          type="file"
          accept={accept}
          multiple={multiple}
          disabled={full}
          className="sr-only"
          onChange={(e) => {
            pick(e.target.files);
            e.target.value = ""; // Supaya file yang sama bisa dipilih lagi setelah dihapus.
          }}
        />
      </label>
      {uploads.items.length > 0 && (
        <ul className="grid grid-cols-1 gap-2">
          {uploads.items.map((item) => (
            <li key={item.id}>
              <UploadRow item={item} uploads={uploads} thumb={<Thumb file={item.file} />} />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function Thumb({ file }: { file: File }) {
  const url = useObjectURL(file);
  const style = "size-14 shrink-0 rounded-full bg-zinc-900/10 object-cover dark:bg-white/10";
  if (!url) return <span className={style} />;
  return file.type.startsWith("video/") ? <video src={url} muted playsInline className={style} /> : <img src={url} alt="" className={style} />;
}

/** Alamat sementara untuk menampilkan file yang belum selesai diupload. */
export function useObjectURL(file?: File): string | null {
  const [url, setUrl] = useState<string | null>(null);
  useEffect(() => {
    if (!file) return setUrl(null);
    const next = URL.createObjectURL(file);
    setUrl(next);
    return () => URL.revokeObjectURL(next);
  }, [file]);
  return url;
}
