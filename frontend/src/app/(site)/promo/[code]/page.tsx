import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { cache } from "react";
import { toApiError } from "@/lib/api";
import type { Promo } from "@/lib/types";
import { visitorApi } from "@/lib/visitor";
import { PromoDetail } from "./PromoDetail";

const getPromo = cache((code: string) =>
  visitorApi<Promo>(`/promos/${encodeURIComponent(code)}`).catch((err: unknown) => {
    if (toApiError(err).status === 404) notFound();
    throw err;
  }),
);

export async function generateMetadata({ params }: { params: Promise<{ code: string }> }): Promise<Metadata> {
  const promo = await getPromo((await params).code);
  const t = await getTranslations("promo");
  return { title: promo.name, description: promo.description || t("intro") };
}

export default async function PromoDetailPage({ params }: { params: Promise<{ code: string }> }) {
  return <PromoDetail promo={await getPromo((await params).code)} />;
}
