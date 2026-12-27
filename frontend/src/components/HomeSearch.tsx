"use client";

import { useRef, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { apiPage, toApiError, type ApiError } from "@/lib/api";
import type { Category, Region, Space } from "@/lib/types";
import { FloatingSpaceSearch, type SpaceSearchParams } from "./FloatingSpaceSearch";
import { FormError } from "./FormError";
import { appendSpaces, MoreSpaces } from "./MoreSpaces";
import { RegionBadge, RegionNotice } from "./Region";
import { SpaceTile } from "./SpaceTile";

type State = { status: "idle" | "loading" } | { status: "done"; spaces: Space[]; query: string; total: number } | { status: "error"; error: ApiError };

/** Search di atas Home. Setelah tombol Cari diklik, hasilnya menggantikan `children` (grid landing). */
export function HomeSearch({ region, categories, children }: { region: Region | null; categories: Category[]; children: ReactNode }) {
  const t = useTranslations("search");
  const [state, setState] = useState<State>({ status: "idle" });
  const pending = useRef<AbortController>(null);

  async function search({ category, query, date, duration, capacity }: SpaceSearchParams) {
    pending.current?.abort(); // Jawaban pencarian lama tidak boleh menimpa yang baru.
    const ctrl = new AbortController();
    pending.current = ctrl;
    const params = new URLSearchParams({ hours: String(duration), min_capacity: String(capacity) });
    if (category !== "all") params.set("category", category);
    if (query.trim()) params.set("q", query.trim());
    if (date) params.set("date", date);

    setState({ status: "loading" });
    try {
      const { items, total } = await apiPage<Space>(`/spaces?${params}`, { signal: ctrl.signal });
      if (!ctrl.signal.aborted) setState({ status: "done", spaces: items, query: String(params), total });
    } catch (err) {
      if (!ctrl.signal.aborted) setState({ status: "error", error: toApiError(err) });
    }
  }

  function reset() {
    pending.current?.abort();
    setState({ status: "idle" });
  }

  return (
    <>
      <section aria-label={t("label")} className="pt-4 pb-10 sm:pt-10">
        <h1 className="mb-4 text-center">{t("heading")}</h1>
        <RegionBadge region={region} className="mb-6 text-center" />
        {region?.supported === false ? <RegionNotice region={region} className="mx-auto" /> : <FloatingSpaceSearch categories={categories} onSearch={search} />}
      </section>
      {state.status === "idle" ? (
        children
      ) : (
        <section aria-label={t("results")}>
          <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
            <h2 role="status" className="text-2xl">
              {state.status === "loading" && t("loading")}
              {state.status === "done" && (state.spaces.length ? t("found", { count: state.total }) : t("none"))}
              {state.status === "error" && t("failed")}
            </h2>
            <button type="button" className="btn-quiet" onClick={reset}>
              {t("clear")}
            </button>
          </div>
          {state.status === "error" && <FormError error={state.error} />}
          {state.status === "done" && state.spaces.length === 0 && (
            <p>{t("noneHint")}</p>
          )}
          {state.status === "done" && (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {state.spaces.map((s) => (
                <SpaceTile key={s.id} space={s} className="h-64" />
              ))}
            </div>
          )}
          {state.status === "done" && (
            <MoreSpaces key={state.query} query={state.query} shown={state.spaces.length} total={state.total} onLoaded={(next) => setState({ ...state, spaces: appendSpaces(state.spaces, next) })} />
          )}
        </section>
      )}
    </>
  );
}
