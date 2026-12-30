import { TicketPercent } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { PromoRow } from "@/components/PromoRow";
import { titled } from "@/lib/meta";
import type { Promo } from "@/lib/types";
import { visitorApi } from "@/lib/visitor";
import { SavedPromos } from "./SavedPromos";

export const generateMetadata = titled("promo");

export default async function PromoPage() {
  const [t, promos] = await Promise.all([getTranslations("promo"), visitorApi<Promo[]>("/promos").catch(() => null)]);
  return (
    <div className="grid grid-cols-1 gap-8">
      <header className="grid gap-2">
        <h1>{t("title")}</h1>
        <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
      </header>
      <SavedPromos />
      {!promos?.length ? (
        <section className="glass-panel grid justify-items-center gap-3 p-8 text-center">
          <TicketPercent className="size-10 text-zinc-500 dark:text-zinc-400" strokeWidth={1.5} aria-hidden />
          <p role="status">{t(promos ? "none" : "loadError")}</p>
        </section>
      ) : (
        <>
          <PromoRow title={t("fromPlatform")} promos={promos.filter((p) => p.funded_by === "admin")} />
          <PromoRow title={t("fromOwners")} promos={promos.filter((p) => p.funded_by === "spaceowner")} />
        </>
      )}
    </div>
  );
}
