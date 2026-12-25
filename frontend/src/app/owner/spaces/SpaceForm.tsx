"use client";

import { notFound, useRouter } from "next/navigation";
import { useEffect, useState, type ComponentProps, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { AddressFields } from "@/components/AddressFields";
import { FormError } from "@/components/FormError";
import { LocationFields } from "@/components/LocationFields";
import { DEFAULT_HOURS, OperatingHoursEditor } from "@/components/OperatingHoursEditor";
import { SpaceMediaFields, useSpaceMedia } from "@/components/SpaceMedia";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { toLocation } from "@/lib/maps";
import { CURRENCY_OF, SYMBOL } from "@/lib/money";
import { isAdmin } from "@/lib/roles";
import type { Category, Session, Space } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { useOwner } from "../OwnerShell";

const LIST = "/owner/spaces";

/** Pendaftaran space baru, atau mengubah space milik sendiri kalau id diisi. */
export function SpaceForm({ id }: { id?: string }) {
  const t = useTranslations("spaces");
  const session = useSession();
  const signedIn = !!session;
  const [data, setData] = useState<{ categories: Category[]; space?: Space } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    if (!signedIn) return;
    Promise.all([api<Category[]>("/categories"), id ? api<Space[]>("/provider/spaces") : []])
      .then(([categories, mine]) => setData({ categories, space: mine.find((s) => s.id === id) }))
      .catch((err: unknown) => {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      });
  }, [signedIn, id]);

  if (!session) return null;
  if (id && data && !data.space) notFound();
  return (
    <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-4">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && <Fields session={session} categories={data.categories} space={data.space} />}
    </div>
  );
}

/** compact: tetap dua kolom di layar kecil, untuk isian angka yang pendek. */
function Card({ title, compact, children }: { title: string; compact?: boolean; children: ReactNode }) {
  return (
    <section className={`glass-panel grid items-end gap-4 p-5 ${compact ? "grid-cols-2" : "grid-cols-1 sm:grid-cols-2"}`}>
      <h2 className={compact ? "col-span-2" : "sm:col-span-2"}>{title}</h2>
      {children}
    </section>
  );
}

function Fields({ session, categories, space }: { session: Session; categories: Category[]; space?: Space }) {
  const t = useTranslations("spaces");
  const common = useTranslations("common");
  const upload = useTranslations("upload");
  const categoryName = useCategoryName();
  const router = useRouter();
  const { toast } = useOwner();
  const [kept, setKept] = useState(space?.media ?? []);
  const media = useSpaceMedia(kept);
  const [hours, setHours] = useState(space?.operating_hours ?? DEFAULT_HOURS);
  const [timezone, setTimezone] = useState(space?.timezone ?? "Asia/Jakarta");
  const [country, setCountry] = useState(space?.country ?? "ID");
  const [location, setLocation] = useState({
    latitude: space?.latitude?.toString() ?? "",
    longitude: space?.longitude?.toString() ?? "",
    google_maps_url: space?.google_maps_url ?? "",
  });
  const { error, busy, run } = useSubmit((message) => {
    toast(message);
    router.push(LIST);
  });

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const text = (k: string) => String(data.get(k) ?? "").trim();
    void run(async () => {
      const problem = media.problem();
      if (problem) throw problem;
      await api(space ? `/provider/spaces/${space.id}` : "/provider/spaces", {
        method: space ? "PUT" : "POST",
        body: {
          title: text("title"),
          description: text("description"),
          category_id: text("category_id"),
          country,
          province_state: text("province_state"),
          regency_district: text("regency_district"),
          subdistrict: text("subdistrict"),
          address: text("address"),
          postal_code: text("postal_code"),
          po_box: text("po_box"),
          area_sqm: Number(text("area_sqm")),
          max_capacity: Number(text("max_capacity")),
          price_per_hour: Number(text("price_per_hour")),
          min_duration_hours: Number(text("min_duration_hours")),
          duration_step_hours: Number(text("duration_step_hours")),
          buffer_minutes: Number(text("buffer_minutes")),
          media: media.media.map(({ media_type, url }) => ({ media_type, url })),
          timezone,
          operating_hours: hours,
          ...toLocation(location),
        },
      });
      if (space) return t("updated", { title: text("title") });
      return isAdmin(session.user.role) ? t("live") : t("sent"); // Space milik admin langsung tayang.
    });
  }

  const input = (name: keyof Space, label: string, props: ComponentProps<"input"> = {}) => (
    <label className="field">
      {label}
      <input name={name} required className="glass-input" {...props} defaultValue={space ? String(space[name]) : props.defaultValue} />
    </label>
  );

  return (
    <form onSubmit={submit} className="grid grid-cols-1 items-start gap-4 lg:grid-cols-12">
      <div className="grid min-w-0 grid-cols-1 gap-4 lg:col-span-7">
        <Card title={t("cardBasic")}>
          {input("title", t("name"), { minLength: 3, maxLength: 100 })}
          <label className="field">
            {common("category")}
            <select name="category_id" required defaultValue={space?.category_id} className="glass-input">
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {categoryName(c.slug, c.name)}
                </option>
              ))}
            </select>
          </label>
          <label className="field sm:col-span-2">
            {t("description")}
            <textarea name="description" required rows={3} maxLength={10000} defaultValue={space?.description} className="glass-input" />
          </label>
        </Card>
        <Card title={t("cardPlace")}>
          <AddressFields space={space} country={country} onCountry={setCountry} onTimezone={setTimezone} />
          <div className="sm:col-span-2">
            <LocationFields value={location} onChange={setLocation} />
          </div>
        </Card>
      </div>
      <div className="grid min-w-0 grid-cols-1 gap-4 lg:col-span-5">
        <Card title={t("cardRules")} compact>
          {input("area_sqm", t("area"), { type: "number", min: 0.01, step: "0.01" })}
          {input("max_capacity", t("capacity"), { type: "number", min: 1 })}
          {input("price_per_hour", t("price", { currency: SYMBOL[CURRENCY_OF[country]] }), { type: "number", min: 1 })}
          {input("min_duration_hours", t("minDuration"), { type: "number", min: 1, max: 24, defaultValue: 1 })}
          {input("duration_step_hours", t("step"), { type: "number", min: 1, max: 24, defaultValue: 1 })}
          {input("buffer_minutes", t("buffer"), { type: "number", min: 0, max: 240, defaultValue: 0 })}
        </Card>
        <Card title={t("cardMedia")}>
          <div className="sm:col-span-2">
            <OperatingHoursEditor hours={hours} timezone={timezone} onHours={setHours} onTimezone={setTimezone} />
            {space && <p className="field-hint mt-2">{t("hoursNote")}</p>}
          </div>
          <div className="sm:col-span-2">
            <SpaceMediaFields value={media} kept={kept} onKept={setKept} />
          </div>
          <div className="grid gap-4 sm:col-span-2">
            <FormError error={error} />
            <button className="btn w-full" disabled={busy || media.busy}>
              {media.busy ? upload("wait") : busy ? t("saving") : space ? t("saveChanges") : t("register")}
            </button>
          </div>
        </Card>
      </div>
    </form>
  );
}
