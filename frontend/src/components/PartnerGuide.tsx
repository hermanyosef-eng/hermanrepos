"use client";

import { Building2, CalendarDays, Route, Sparkles } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import type { PartnerGoal } from "@/lib/partnerGoals";
import { capabilities, HOSTING_HOME } from "@/lib/roles";
import type { Capability } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { ECOSYSTEM_CARD, ECOSYSTEM_ICON } from "./Ecosystem";

const PARTNER_GOALS = [
  { role: "space", icon: Building2, capability: "spaces" },
  { role: "event", icon: CalendarDays, capability: "events" },
  { role: "experience", icon: Route, capability: "experiences" },
  { role: "talent", icon: Sparkles, capability: null },
] as const satisfies readonly { role: PartnerGoal; icon: typeof Route; capability: Capability | null }[];

/** Pilih satu atau beberapa jalur mitra. Hosting diverifikasi sekali lewat satu alur KTP; talent punya formulirnya sendiri. */
export function PartnerGuide({ selected }: { selected?: PartnerGoal }) {
  const t = useTranslations("ecosystem");
  const router = useRouter();
  const session = useSession();
  const enabled = capabilities(session?.user);
  const [picked, setPicked] = useState<PartnerGoal[]>(selected ? [selected] : []);

  const hosting = PARTNER_GOALS.flatMap((g) => (g.capability && picked.includes(g.role) && !enabled.includes(g.capability) ? [g.capability] : []));
  const talent = picked.includes("talent");

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const chosen: Capability[] = PARTNER_GOALS.flatMap((g) => (g.capability && picked.includes(g.role) ? [g.capability] : []));
    let target = talent ? "/talent/register" : HOSTING_HOME[chosen[0] ?? "spaces"];
    if (hosting.length > 0) target = `/become-spaceowner?${new URLSearchParams({ goals: hosting.join(","), ...(talent && { next: "/talent/register" }) })}`;
    router.push(session ? target : `/register?${new URLSearchParams({ next: target })}`);
  }

  return (
    <form onSubmit={submit} className="grid gap-5">
      <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("pick")}</p>
      <ul className="grid grid-cols-1 gap-5 md:grid-cols-2 xl:grid-cols-4">
        {PARTNER_GOALS.map(({ role, icon: Icon, capability }) => {
          const active = !!capability && enabled.includes(capability);
          const checked = picked.includes(role);
          return (
            <li key={role} id={role} className="scroll-mt-28">
              <label className={`flex h-full cursor-pointer flex-col gap-4 ${ECOSYSTEM_CARD} ${checked ? "border-brand dark:border-brand" : ""}`}>
                <span className="flex items-center justify-between gap-3">
                  <span className={ECOSYSTEM_ICON}>
                    <Icon className="size-5" strokeWidth={1.75} aria-hidden />
                  </span>
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={(e) => setPicked((list) => (e.target.checked ? [...list, role] : list.filter((r) => r !== role)))}
                    className="size-5 accent-brand"
                  />
                </span>
                <span className="text-lg font-bold">{t(`${role}.title`)}</span>
                {active && <span className="badge-info w-fit">{t("active")}</span>}
                <span className="text-sm text-zinc-600 dark:text-zinc-300">{t(`${role}.body`)}</span>
                <ol className="grid list-decimal gap-2 ps-5 text-sm">
                  <li>{t(`${role}.step1`)}</li>
                  <li>{t(`${role}.step2`)}</li>
                  <li>{t(`${role}.step3`)}</li>
                </ol>
              </label>
            </li>
          );
        })}
      </ul>
      {/* Disembunyikan sampai sesi terbaca, supaya mitra tidak sempat diarahkan mendaftar. */}
      <button className={`btn min-h-11 justify-center justify-self-start ${session === undefined ? "invisible" : ""}`} disabled={picked.length === 0}>
        {t("continue")}
      </button>
    </form>
  );
}
