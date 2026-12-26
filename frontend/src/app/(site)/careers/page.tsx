import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { api } from "@/lib/api";
import type { Career } from "@/lib/types";
import { CareerList } from "./CareerList";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("careers");
  return { title: t("title"), description: t("intro") };
}

export default async function CareersPage() {
  const [jobs, t] = await Promise.all([api<Career[]>("/careers"), getTranslations("careers")]);
  return (
    <div className="mx-auto grid max-w-3xl grid-cols-1 gap-5">
      <div className="grid gap-2">
        <h1 className="text-3xl md:text-4xl">{t("title")}</h1>
        <p className="text-lg text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
      </div>
      <CareerList jobs={jobs} />
    </div>
  );
}
