"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { baseURL } from "@/lib/api";

/** Foto KYC tidak punya alamat publik, jadi diambil dengan sesi login lalu ditampilkan dari memori browser. */
/** body diisi untuk arsip: dikirim sebagai POST berisi dasar hukum pembukaannya. */
export function KycPhoto({ path, label, watermark, body }: { path: string; label: string; watermark?: string; body?: string }) {
  const t = useTranslations("kyc");
  const [url, setUrl] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const stop = new AbortController();
    let made: string | null = null;
    setUrl(null);
    setFailed(false);
    const post = body ? { method: "POST", headers: { "Content-Type": "application/json" }, body } : {};
    fetch(baseURL + path, { ...post, credentials: "include", cache: "no-store", signal: stop.signal })
      .then(async (res) => {
        if (!res.ok) throw new Error(String(res.status));
        const blob = await res.blob();
        if (stop.signal.aborted) return;
        made = URL.createObjectURL(blob);
        setUrl(made);
      })
      .catch(() => {
        if (!stop.signal.aborted) setFailed(true);
      });
    return () => {
      stop.abort();
      if (made) URL.revokeObjectURL(made);
    };
  }, [path, body]);

  return (
    <figure className="grid min-w-0 gap-1.5">
      {url && watermark ? (
        // Tanpa tautan "buka ukuran penuh": gambar polos tidak boleh tampil di luar watermark.
        <div className="relative overflow-hidden rounded-[24px]">
          <img src={url} alt={label} draggable={false} className="aspect-[4/3] w-full bg-zinc-900/[0.06] object-contain select-none dark:bg-white/10" />
          <div aria-hidden className="pointer-events-none absolute inset-[-50%] flex -rotate-[30deg] flex-col items-center justify-around select-none">
            {[0, 1, 2, 3, 4, 5].map((row) => (
              <span key={row} dir="ltr" className="text-[0.7rem] font-semibold whitespace-nowrap text-white/60 [text-shadow:0_0_2px_rgb(0_0_0/70%)]">
                {watermark}
              </span>
            ))}
          </div>
        </div>
      ) : url ? (
        <a href={url} target="_blank" rel="noreferrer" aria-label={t("openPhoto", { name: label })} className="rounded-[24px]">
          <img src={url} alt="" className="aspect-[4/3] w-full rounded-[24px] bg-zinc-900/[0.06] object-contain dark:bg-white/10" />
        </a>
      ) : (
        <div className="grid aspect-[4/3] place-items-center rounded-[24px] bg-zinc-900/[0.06] p-4 text-center text-sm dark:bg-white/10">{failed && t("photoFailed")}</div>
      )}
      <figcaption className="text-sm font-semibold">{label}</figcaption>
    </figure>
  );
}
