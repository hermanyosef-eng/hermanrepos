"use client";

import { Plus } from "lucide-react";
import Link from "next/link";
import { notFound, useRouter } from "next/navigation";
import { useEffect, useState, type ComponentProps, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { AddressFields, addressOf, timezoneFor, type AddressValues } from "@/components/AddressFields";
import { CategorySelect } from "@/components/CategorySelect";
import { FormError } from "@/components/FormError";
import { LocationMapPicker, type LocationChange, type LocationValue } from "@/components/LocationMapPicker";
import { DEFAULT_HOURS, OperatingHoursEditor } from "@/components/OperatingHoursEditor";
import { useCountry } from "@/components/RegionConfig";
import { emptyRoom, roomBody, RoomFields, type RoomDraft } from "@/components/RoomFields";
import { SpaceMediaFields, useSpaceMedia } from "@/components/SpaceMedia";
import { UnsavedGuard } from "@/components/UnsavedGuard";
import type { Country } from "@/lib/address";
import { api, ApiError, setSession, toApiError } from "@/lib/api";
import { SYMBOL } from "@/lib/money";
import { OFFICIAL_HOST, isAdmin } from "@/lib/roles";
import type { Category, Profile, Session, Space } from "@/lib/types";
import { useCategories } from "@/lib/useCategories";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { useOwner } from "../OwnerShell";

const LIST = "/owner/spaces";

/** Kebijakan reschedule dan pembatalan; batasnya sama dengan PolicyInput di space-service. */
const RULES = [
  ["reschedule_deadline_days", { min: 1, max: 60, defaultValue: 1 }],
  ["cancel_free_days_before", { min: 0, max: 60, defaultValue: 3 }],
  ["late_cancel_penalty_percent", { min: 0, max: 100, step: "0.01", defaultValue: 50 }],
] as const;

/** Pendaftaran space baru, atau mengubah space milik sendiri kalau id diisi. */
export function SpaceForm({ id }: { id?: string }) {
  const t = useTranslations("spaces");
  const session = useSession();
  const signedIn = !!session;
  const [data, setData] = useState<{ country: Country; space?: Space } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const { categories, error: categoriesError } = useCategories();

  useEffect(() => {
    if (!signedIn) return;
    Promise.all([api<Profile>("/users/me"), id ? api<Space[]>("/provider/spaces") : []])
      .then(([{ registered_country }, mine]) => {
        const space = mine.find((s) => s.id === id);
        const country = space?.country ?? registered_country;
        if (!country) throw new ApiError("", 403, [], "COUNTRY_UNSET");
        setData({ country, space });
      })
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
      <FormError error={error ?? categoriesError} />
      {!(data && categories) && !error && !categoriesError && <p role="status">{t("loading")}</p>}
      {data && categories && <Fields session={session} categories={categories} country={data.country} space={data.space} />}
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

function Fields({ session, categories, country, space }: { session: Session; categories: Category[]; country: Country; space?: Space }) {
  const t = useTranslations("spaces");
  const roomText = useTranslations("rooms");
  const policy = useTranslations("policy");
  const common = useTranslations("common");
  const upload = useTranslations("upload");
  const router = useRouter();
  const { toast } = useOwner();
  const [kept, setKept] = useState(space?.media ?? []);
  const media = useSpaceMedia(kept);
  const [hours, setHours] = useState(space?.operating_hours ?? DEFAULT_HOURS);
  const config = useCountry(country);
  const [timezone, setTimezone] = useState(space?.timezone ?? config.timezones[0].value);
  // Hanya untuk space baru; room di space yang sudah ada diatur di halamannya sendiri.
  const [rooms, setRooms] = useState<(RoomDraft & { key: number })[]>([]);
  const currency = space?.currency ?? config.currency;
  const managed = !!space && space.rooms.length > 1;
  const [location, setLocation] = useState<LocationValue>({
    latitude: space?.latitude ?? null,
    longitude: space?.longitude ?? null,
    google_maps_url: space?.google_maps_url ?? "",
  });
  const [address, setAddress] = useState(() => addressOf(space));
  const { error, busy, run } = useSubmit((message) => {
    toast(message);
    router.push(LIST);
  });

  const [dirty, setDirty] = useState(false);
  const edited = <A extends unknown[]>(change: (...args: A) => void) => (...args: A) => {
    setDirty(true);
    change(...args);
  };

  function editAddress(patch: Partial<AddressValues>) {
    setAddress((a) => ({ ...a, ...patch }));
    const zone = patch.province_state && timezoneFor(country, config.address.fields, patch.province_state);
    if (zone) setTimezone(zone);
  }

  function moveTo({ latitude, longitude, google_maps_url, ...found }: LocationChange) {
    setLocation({ latitude, longitude, google_maps_url });
    editAddress(found);
  }

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const text = (k: string) => String(data.get(k) ?? "").trim();
    // Kolom yang disembunyikan karena room-nya lebih dari satu memakai nilai yang tersimpan.
    const number = (k: "max_capacity" | "price_per_hour" | "min_duration_hours" | "duration_step_hours" | "buffer_minutes") =>
      Number(data.has(k) ? text(k) : (space?.[k] ?? 0));
    void run(async () => {
      const problem = media.problem();
      if (problem) throw problem;
      await api(space ? `/provider/spaces/${space.id}` : "/provider/spaces", {
        method: space ? "PUT" : "POST",
        body: {
          title: text("title"),
          host_display_name: text("host_display_name"),
          contact_phone: text("contact_phone"),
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
          max_capacity: number("max_capacity"),
          price_per_hour: number("price_per_hour"),
          min_duration_hours: number("min_duration_hours"),
          duration_step_hours: number("duration_step_hours"),
          buffer_minutes: number("buffer_minutes"),
          reschedule_deadline_days: Number(text("reschedule_deadline_days")),
          cancel_free_days_before: Number(text("cancel_free_days_before")),
          late_cancel_penalty_percent: Number(text("late_cancel_penalty_percent")),
          rooms: rooms.map((r) => ({
            ...roomBody(r),
            min_duration_hours: number("min_duration_hours"),
            duration_step_hours: number("duration_step_hours"),
            buffer_minutes: number("buffer_minutes"),
          })),
          media: media.media.map(({ media_type, url }) => ({ media_type, url })),
          timezone,
          operating_hours: hours,
          ...location,
        },
      });
      if (space) return t("updated", { title: text("title") });
      return admin ? t("live") : t("sent"); // Space milik admin langsung tayang.
    });
  }

  const admin = isAdmin(session.user.role);
  const input = (name: keyof Space, label: string, props: ComponentProps<"input"> = {}) => (
    <label className="field">
      {label}
      <input name={name} required className="glass-input" {...props} defaultValue={space ? String(space[name]) : props.defaultValue} />
    </label>
  );

  return (
    <form onSubmit={submit} onChange={() => setDirty(true)} className="grid grid-cols-1 items-start gap-4 lg:grid-cols-12">
      <UnsavedGuard dirty={dirty} note={t("leaveNote")} />
      <div className="grid min-w-0 grid-cols-1 gap-4 lg:col-span-7">
        <Card title={t("cardBasic")}>
          {input("title", t("name"), { minLength: 3, maxLength: 100 })}
          <CategorySelect
            by="id"
            name="category_id"
            categories={categories}
            current={space && { id: space.category_id, slug: space.category_slug, name: space.category_name }}
            defaultValue={space?.category_id}
          />
          <div className="grid gap-1.5 sm:col-span-2">
            <label className="field">
              {t("hostName")}
              <input
                name="host_display_name"
                required={admin}
                minLength={2}
                maxLength={100}
                defaultValue={space?.host_display_name || (admin ? session.user.owner_display_name || OFFICIAL_HOST : "")}
                aria-describedby="host-hint"
                className="glass-input"
              />
            </label>
            <p id="host-hint" className="field-hint text-zinc-600 dark:text-zinc-300">
              {t(admin ? "hostNameAdminHint" : "hostNameHint")}
            </p>
          </div>
          <label className="field sm:col-span-2">
            {t("description")}
            <textarea name="description" required rows={3} maxLength={10000} defaultValue={space?.description} className="glass-input" />
          </label>
        </Card>
        <Card title={t("cardPlace")}>
          <div className="min-w-0 sm:col-span-2">
            <LocationMapPicker country={country} value={location} onLocationChange={edited(moveTo)} fillsAddress />
          </div>
          <AddressFields space={space} country={country} value={address} onChange={(name, value) => editAddress({ [name]: value })} />
          <div className="grid gap-1.5 sm:col-span-2">
            <label className="field">
              {t("contactPhone")}
              <input
                name="contact_phone"
                type="tel"
                defaultValue={space?.contact_phone ?? ""}
                maxLength={32}
                placeholder={config.phone.example}
                autoComplete="off"
                dir="ltr"
                aria-describedby="contact-phone-hint"
                className="glass-input rtl:text-end"
              />
            </label>
            <p id="contact-phone-hint" className="field-hint text-zinc-600 dark:text-zinc-300">
              {t("contactPhoneHint")}
            </p>
          </div>
        </Card>
      </div>
      <div className="grid min-w-0 grid-cols-1 gap-4 lg:col-span-5">
        <Card title={t("cardRules")} compact>
          {input("area_sqm", t("area"), { type: "number", min: 0.01, step: "0.01" })}
          {!managed && rooms.length === 0 && (
            <>
              {input("max_capacity", t("capacity"), { type: "number", min: 1 })}
              {input("price_per_hour", t("price", { currency: SYMBOL[currency] }), { type: "number", min: 1 })}
            </>
          )}
          {!managed && (
            <>
              {input("min_duration_hours", t("minDuration"), { type: "number", min: 1, max: 24, defaultValue: 1 })}
              {input("duration_step_hours", t("step"), { type: "number", min: 1, max: 24, defaultValue: 1 })}
              {input("buffer_minutes", t("buffer"), { type: "number", min: 0, max: 240, defaultValue: 0 })}
            </>
          )}
        </Card>
        <section className="glass-panel grid grid-cols-1 gap-4 p-5">
          <h2>{policy("title")}</h2>
          {RULES.map(([name, props]) => (
            <div key={name} className="grid gap-1.5">
              {input(name, policy(`label-${name}`), { type: "number", inputMode: "decimal", "aria-describedby": `hint-${name}`, ...props })}
              <p id={`hint-${name}`} className="field-hint text-zinc-600 dark:text-zinc-300">
                {policy(`hint-${name}`)}
              </p>
            </div>
          ))}
          {space && <p className="text-sm">{policy("existing")}</p>}
        </section>
        <section className="glass-panel grid grid-cols-1 gap-4 p-5">
          <div>
            <h2>{roomText("title")}</h2>
            <p className="mt-1 text-sm">{roomText(space ? "managedNote" : rooms.length ? "sharedRules" : "intro")}</p>
          </div>
          {rooms.map((r, i) => (
            <fieldset key={r.key} className="min-w-0 border-t border-zinc-900/10 pt-4 dark:border-white/10">
              <legend className="sr-only">{r.name || roomText("number", { number: i + 1 })}</legend>
              <RoomFields
                value={r}
                onChange={(next) => setRooms((all) => all.map((x) => (x.key === r.key ? { ...next, key: r.key } : x)))}
                categories={categories}
                currency={currency}
              />
              <button
                type="button"
                className="btn-quiet mt-4"
                aria-label={common("deleteItem", { name: r.name || roomText("number", { number: i + 1 }) })}
                onClick={edited(() => setRooms((all) => all.filter((x) => x.key !== r.key)))}
              >
                {common("delete")}
              </button>
            </fieldset>
          ))}
          {space ? (
            <Link href={`${LIST}/${space.id}/rooms`} className="btn-quiet justify-self-start">
              {roomText("manage")}
            </Link>
          ) : (
            rooms.length < 20 && (
              <button
                type="button"
                className="btn-quiet gap-2 justify-self-start"
                onClick={edited(() => setRooms((all) => [...all, { ...emptyRoom(categories[0]?.slug ?? ""), key: (all.at(-1)?.key ?? 0) + 1 }]))}
              >
                <Plus className="size-5" strokeWidth={1.75} aria-hidden />
                {roomText("add")}
              </button>
            )
          )}
        </section>
        <Card title={t("cardMedia")}>
          <div className="sm:col-span-2">
            <OperatingHoursEditor country={country} hours={hours} timezone={timezone} onHours={edited(setHours)} onTimezone={edited(setTimezone)} />
            {space && <p className="field-hint mt-2">{t("hoursNote")}</p>}
          </div>
          <div className="sm:col-span-2">
            <SpaceMediaFields value={media} kept={kept} onKept={edited(setKept)} />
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
