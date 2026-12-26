"use client";

import { MapPin } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import type { Region } from "@/lib/types";
import { useRegionConfig } from "./RegionConfig";

function useCountryName() {
  const names = new Intl.DisplayNames([useLocale()], { type: "region" });
  return (code: string) => names.of(code) ?? code;
}

/** Negara yang sedang dipakai untuk menyaring space. Mengikuti alamat IP, jadi tidak bisa dipilih. */
export function RegionBadge({ region, className = "" }: { region: Region | null; className?: string }) {
  const t = useTranslations("region");
  const name = useCountryName();
  if (!region?.country) return null;
  return (
    <p className={className}>
      <span className="badge">
        <MapPin className="me-1.5 inline size-4 align-[-3px] text-brand" strokeWidth={1.75} aria-hidden />
        <span className="sr-only">{t("label")} </span>
        <bdi>
          {region.country} · {name(region.country)}
        </bdi>
      </span>
    </p>
  );
}

/** Menggantikan pencarian di negara yang belum dilayani, atau kalau negaranya tidak dikenali. */
export function RegionNotice({ region, className = "" }: { region: Region; className?: string }) {
  const t = useTranslations("region");
  const name = useCountryName();
  const countries = new Intl.ListFormat(useLocale(), { type: "conjunction" }).format(useRegionConfig().countries.map((c) => name(c.code)));
  return (
    <p role="status" className={`glass-panel max-w-2xl p-6 ${className}`}>
      {region.country ? t("unsupported", { country: name(region.country), countries }) : t("unknown")}
    </p>
  );
}
