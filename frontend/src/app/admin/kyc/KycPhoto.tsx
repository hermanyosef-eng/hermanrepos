"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { baseURL } from "@/lib/api";

/** Foto KYC tidak punya alamat publik, jadi diambil dengan token lalu ditampilkan dari memori browser. */
export function KycPhoto({ path, token, label }: { path: string; token: string; label: string }) {
  const t = useTranslations("kyc");
  const [url, setUrl] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const stop = new AbortController();
    let made: string | null = null;
    setUrl(null);
    setFailed(false);
    fetch(baseURL + path, { headers: { Authorization: `Bearer ${token}` }, cache: "no-store", signal: stop.signal })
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
  }, [path, token]);

  return (
    <figure className="grid min-w-0 gap-1.5">
      {url ? (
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
