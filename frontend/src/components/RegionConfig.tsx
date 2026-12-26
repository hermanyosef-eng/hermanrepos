"use client";

import { useTranslations } from "next-intl";
import { createContext, use, type ReactNode } from "react";
import { countryConfig, DEFAULT_REGION, type RegionConfig } from "@/lib/region-config";

const Context = createContext(DEFAULT_REGION);

/** Konfigurasi dari backend, dimuat sekali di app/layout.tsx. */
export function RegionConfigProvider({ config, children }: { config: RegionConfig; children: ReactNode }) {
  return <Context value={config}>{children}</Context>;
}

export const useRegionConfig = () => use(Context);

/** Aturan satu negara; tanpa kode berarti negara deployment. */
export const useCountry = (code?: string | null) => countryConfig(use(Context), code);

/** "Nomor WhatsApp" hanya kalau kodenya memang dikirim lewat WhatsApp. */
export function usePhoneLabel() {
  const t = useTranslations();
  return use(Context).phone_otp_channel === "whatsapp" ? t("common.whatsapp") : t("onboarding.phone");
}
