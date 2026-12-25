import { ArrowUpDown, MapPin, Search, type LucideIcon } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { COUNTRIES } from "@/lib/address";
import { SORTS, type Filters, type Sort } from "@/lib/exploreFilters";
import type { City } from "@/lib/types";

interface Props {
  filters: Filters;
  cities: City[];
  onType: (patch: Partial<Filters>) => void;
  onPick: (patch: Partial<Filters>) => void;
}

const CONTROL = "w-full min-w-0 truncate bg-transparent text-sm outline-none placeholder:text-zinc-500 dark:placeholder:text-zinc-400";
// Browser memberi jarak 4px di dalam select, jadi digeser supaya sejajar dengan labelnya.
const SELECT = `${CONTROL} -ms-1`;

/** Kata kunci, lokasi, dan urutan. Pilihan lokasi dan urutan langsung berlaku. */
export function SearchBar({ filters, cities, onType, onPick }: Props) {
  const t = useTranslations();
  const names = new Intl.DisplayNames([useLocale()], { type: "region" });
  const countries = COUNTRIES.filter((c) => cities.some((x) => x.country === c));
  const options = (list: City[]) =>
    list.map((c) => (
      <option key={c.name} value={c.name}>
        {c.name}
      </option>
    ));
  return (
    <div role="search" className="glass-pill flex flex-col gap-1 p-2 max-md:rounded-[28px] md:flex-row md:items-center">
      <Field icon={Search} label={t("explore.keyword")} className="md:flex-1">
        <input
          type="search"
          value={filters.q}
          maxLength={100}
          onChange={(e) => onType({ q: e.target.value })}
          placeholder={t("explore.placeholder")}
          className={CONTROL}
        />
      </Field>
      <Divider />
      <Field icon={MapPin} label={t("common.location")} className="md:w-44 lg:w-52">
        <select
          value={filters.country || filters.city}
          onChange={(e) => {
            const country = COUNTRIES.find((c) => c === e.target.value) ?? "";
            onPick({ country, city: country ? "" : e.target.value });
          }}
          className={SELECT}
        >
          <option value="">{t("explore.allCities")}</option>
          {countries.length < 2
            ? options(cities)
            : countries.map((c) => (
                <optgroup key={c} label={names.of(c)}>
                  <option value={c}>{t("explore.allIn", { country: names.of(c) ?? c })}</option>
                  {options(cities.filter((x) => x.country === c))}
                </optgroup>
              ))}
        </select>
      </Field>
      <Divider />
      <Field icon={ArrowUpDown} label={t("explore.sort")} className="md:w-60 lg:w-72">
        <select value={filters.sort} onChange={(e) => onPick({ sort: e.target.value as Sort })} className={SELECT}>
          {SORTS.map((s) => (
            <option key={s} value={s}>
              {t(`explore.sort-${s}`)}
            </option>
          ))}
        </select>
      </Field>
    </div>
  );
}

function Field({ icon: Icon, label, className, children }: { icon: LucideIcon; label: string; className: string; children: ReactNode }) {
  return (
    <label
      className={`flex min-w-0 items-center gap-3 rounded-2xl px-4 py-2 transition-all duration-300 focus-within:ring-2 focus-within:ring-brand hover:bg-zinc-900/[0.06] md:rounded-full dark:hover:bg-white/10 ${className}`}
    >
      <Icon className="size-4 shrink-0 text-zinc-500 dark:text-zinc-400" strokeWidth={1.75} aria-hidden />
      <span className="grid min-w-0 flex-1 gap-0.5">
        <span className="field-label">{label}</span>
        {children}
      </span>
    </label>
  );
}

const Divider = () => <span aria-hidden className="hidden h-8 w-px shrink-0 bg-zinc-900/15 md:block dark:bg-white/15" />;
