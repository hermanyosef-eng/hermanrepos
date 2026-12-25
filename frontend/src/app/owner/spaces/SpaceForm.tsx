"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { notFound, useRouter } from "next/navigation";
import { useEffect, useState, type ComponentProps, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { LocationFields } from "@/components/LocationFields";
import { DEFAULT_HOURS, OperatingHoursEditor } from "@/components/OperatingHoursEditor";
import { SpaceMediaFields, useSpaceMedia } from "@/components/SpaceMedia";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { toLocation } from "@/lib/maps";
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
  const token = session?.access_token;
  const [data, setData] = useState<{ categories: Category[]; space?: Space } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    if (!token) return;
    Promise.all([api<Category[]>("/categories"), id ? api<Space[]>("/provider/spaces", { token }) : []])
      .then(([categories, mine]) => setData({ categories, space: mine.find((s) => s.id === id) }))
      .catch((err: unknown) => {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      });
  }, [token, id]);

  if (!session) return null;
  if (id && data && !data.space) notFound();
  return (
    <div className="mx-auto grid w-full max-w-3xl grid-cols-1 gap-5">
      <Link href={LIST} className="btn-quiet gap-2 justify-self-start">
        <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
        {t("backToList")}
      </Link>
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && <Fields session={session} categories={data.categories} space={data.space} />}
    </div>
  );
}

function Card({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="glass-panel grid grid-cols-1 gap-4 p-5 sm:grid-cols-2 sm:p-8">
      <h2 className="sm:col-span-2">{title}</h2>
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
  const token = session.access_token;
  const [kept, setKept] = useState(space?.media ?? []);
  const media = useSpaceMedia(token, kept);
  const [hours, setHours] = useState(space?.operating_hours ?? DEFAULT_HOURS);
  const [timezone, setTimezone] = useState(space?.timezone ?? "Asia/Jakarta");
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
        token,
        body: {
          title: text("title"),
          description: text("description"),
          category_id: text("category_id"),
          location_city: text("location_city"),
          address: text("address"),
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
    <form onSubmit={submit} className="grid grid-cols-1 gap-5">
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
          <textarea name="description" required rows={4} defaultValue={space?.description} className="glass-input" />
        </label>
      </Card>
      <Card title={t("cardPlace")}>
        {input("location_city", t("city"))}
        {input("address", t("address"))}
        {input("area_sqm", t("area"), { type: "number", min: 0.01, step: "0.01" })}
        {input("max_capacity", t("capacity"), { type: "number", min: 1 })}
        <div className="sm:col-span-2">
          <LocationFields value={location} onChange={setLocation} />
        </div>
      </Card>
      <Card title={t("cardRules")}>
        {input("price_per_hour", t("price"), { type: "number", min: 1 })}
        {input("min_duration_hours", t("minDuration"), { type: "number", min: 1, max: 24, defaultValue: 1 })}
        {input("duration_step_hours", t("step"), { type: "number", min: 1, max: 24, defaultValue: 1 })}
        {input("buffer_minutes", t("buffer"), { type: "number", min: 0, max: 240, defaultValue: 0 })}
      </Card>
      <Card title={t("cardMedia")}>
        <div className="sm:col-span-2">
          <SpaceMediaFields value={media} kept={kept} onKept={setKept} />
        </div>
        <div className="sm:col-span-2">
          <OperatingHoursEditor hours={hours} timezone={timezone} onHours={setHours} onTimezone={setTimezone} />
        </div>
      </Card>
      {space && <p className="px-1">{t("hoursNote")}</p>}
      <FormError error={error} />
      <button className="btn" disabled={busy || media.busy}>
        {media.busy ? upload("wait") : busy ? t("saving") : space ? t("saveChanges") : t("register")}
      </button>
    </form>
  );
}
