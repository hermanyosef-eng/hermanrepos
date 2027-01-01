import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PARTNER_ROLES } from "@/components/Ecosystem";
import { PartnerGuide } from "@/components/PartnerGuide";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("ecosystem");
  return { title: t("pageTitle"), description: t("headline") };
}

export default async function BecomeAPartnerPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const [{ role }, t] = await Promise.all([searchParams, getTranslations("ecosystem")]);
  return (
    <div className="grid gap-8">
      <header className="grid gap-2">
        <h1>{t("pageTitle")}</h1>
        <p className="max-w-2xl text-zinc-600 dark:text-zinc-300">{t("headline")}</p>
      </header>
      <PartnerGuide selected={PARTNER_ROLES.find((r) => r.role === role)?.role} />
    </div>
  );
}
