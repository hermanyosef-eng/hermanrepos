"use client";

import { Plus } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { LocationForm } from "@/components/LocationForm";
import { Modal } from "@/components/Modal";
import { OperatingHoursEditor } from "@/components/OperatingHoursEditor";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { categoryStyle } from "@/lib/categories";
import { useFormat } from "@/lib/format";
import { SPACE_BADGE, spaceStatus } from "@/lib/status";
import type { Space } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";

type Editing = { space: Space; part: "location" | "hours" };

export function MySpaces() {
  const t = useTranslations();
  const signedIn = !!useSession();
  const [spaces, setSpaces] = useState<Space[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [editing, setEditing] = useState<Editing | null>(null);

  const load = useCallback(async () => {
    if (!signedIn) return;
    try {
      setSpaces(await api<Space[]>("/provider/spaces"));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [signedIn]);
  useEffect(() => void load(), [load]);

  if (!signedIn) return null;
  const saved = async () => {
    await load();
    setEditing(null);
  };
  return (
    <div className="grid grid-cols-1 gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p role="status" className="px-1 font-semibold">
          {spaces ? t("spaces.count", { count: spaces.length }) : !error && t("spaces.loading")}
        </p>
        <Link href="/owner/spaces/new" className="btn gap-2 ps-5">
          <Plus className="size-5" strokeWidth={1.75} aria-hidden />
          {t("spaces.register")}
        </Link>
      </div>
      <FormError error={error} />
      {spaces?.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("spaces.empty")}</p>}
      <ul className="grid grid-cols-1 gap-5 md:grid-cols-2 2xl:grid-cols-3">
        {spaces?.map((s) => (
          <SpaceCard key={s.id} space={s} onEdit={(part) => setEditing({ space: s, part })} />
        ))}
      </ul>
      {editing?.part === "location" && (
        <Modal title={t("admin.locationOf", { title: editing.space.title })} onClose={() => setEditing(null)}>
          <LocationForm space={editing.space} path={`/provider/spaces/${editing.space.id}/location`} onSaved={saved} />
        </Modal>
      )}
      {editing?.part === "hours" && (
        <Modal title={t("spaces.hoursOf", { title: editing.space.title })} onClose={() => setEditing(null)}>
          <HoursForm space={editing.space} onSaved={saved} />
        </Modal>
      )}
    </div>
  );
}

function SpaceCard({ space: s, onEdit }: { space: Space; onEdit: (part: Editing["part"]) => void }) {
  const t = useTranslations();
  const f = useFormat();
  const categoryName = useCategoryName();
  const cover = s.media.find((m) => m.media_type === "IMAGE");
  const status = spaceStatus(s);
  return (
    <li className="glass-panel flex flex-col overflow-hidden">
      <div className="relative aspect-[16/10] bg-zinc-900/[0.06] dark:bg-white/5">
        {/* URL media berasal dari provider (domain bebas), jadi tidak lewat optimizer next/image. */}
        {/* eslint-disable-next-line @next/next/no-img-element */}
        {cover && <img src={cover.url} alt="" loading="lazy" className="absolute inset-0 size-full object-cover" />}
      </div>
      <div className="flex flex-1 flex-col gap-4 p-5">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <h2 className="wrap-anywhere" dir="auto">
              {/* Halaman publiknya baru ada setelah disetujui. */}
              {s.is_active ? (
                <Link href={`/spaces/${s.slug}`} className="hover:underline">
                  {s.title}
                </Link>
              ) : (
                s.title
              )}
            </h2>
            <p className={`text-sm font-semibold ${categoryStyle(s.category_slug).text}`}>{categoryName(s.category_slug, s.category_name)}</p>
          </div>
          <span className={`shrink-0 ${SPACE_BADGE[status]}`}>{t(`spaces.status-${status}`)}</span>
        </div>
        <div className="mt-auto flex flex-wrap items-baseline justify-between gap-x-3">
          <p className="text-lg font-semibold tabular-nums">{t(s.rooms.length > 1 ? "rooms.from" : "common.perHour", { price: f.money(s.price_per_hour, s.currency) })}</p>
          <p className="font-semibold">{t("rooms.count", { count: s.rooms.length })}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link href={`/owner/spaces/${s.id}/rooms`} className="btn-quiet" aria-label={t("rooms.manageOf", { title: s.title })}>
            {t("rooms.manage")}
          </Link>
          <Link href={`/owner/spaces/${s.id}/checkin`} className="btn-quiet" aria-label={t("webCheckin.manageOf", { title: s.title })}>
            {t("webCheckin.manage")}
          </Link>
          <button type="button" className="btn-quiet" aria-label={t("admin.editLocationOf", { title: s.title })} onClick={() => onEdit("location")}>
            {t("spaces.editLocation")}
          </button>
          <button type="button" className="btn-quiet" aria-label={t("spaces.hoursOf", { title: s.title })} onClick={() => onEdit("hours")}>
            {t("spaces.hours")}
          </button>
          <Link href={`/owner/spaces/${s.id}/edit`} className="btn-quiet" aria-label={t("common.editItem", { name: s.title })}>
            {t("common.edit")}
          </Link>
        </div>
      </div>
    </li>
  );
}

function HoursForm({ space, onSaved }: { space: Space; onSaved: () => Promise<void> }) {
  const t = useTranslations("spaces");
  const [hours, setHours] = useState(space.operating_hours);
  const [timezone, setTimezone] = useState(space.timezone);
  const { error, busy, run } = useSubmit(() => void onSaved());
  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        void run(async () => {
          await api(`/provider/spaces/${space.id}/operating-hours`, { method: "PUT", body: { timezone, operating_hours: hours } });
          return "";
        });
      }}
    >
      <OperatingHoursEditor country={space.country} hours={hours} timezone={timezone} onHours={setHours} onTimezone={setTimezone} />
      <p>{t("hoursNote")}</p>
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy}>
        {t("saveHours")}
      </button>
    </form>
  );
}
