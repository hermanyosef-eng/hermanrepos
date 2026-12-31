"use client";

import { Plus } from "lucide-react";
import { notFound } from "next/navigation";
import { useCallback, useEffect, useState, type ComponentProps, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { AccessNoteModal } from "@/components/AccessNoteModal";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { RoomStatusNotice } from "@/components/RoomStatusNotice";
import { draftOf, emptyRoom, roomBody, RoomFields } from "@/components/RoomFields";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { categoryStyle } from "@/lib/categories";
import { useFormat } from "@/lib/format";
import type { Category, Room, Space } from "@/lib/types";
import { useCategories } from "@/lib/useCategories";
import { useCategoryName } from "@/lib/useCategoryName";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { useOwner } from "../../../OwnerShell";
import { Blackouts } from "./Blackouts";
import { CalendarImport } from "./CalendarImport";
import { CalendarSync } from "./CalendarSync";
import { PricingButton } from "./PricingForm";
import { PackagesButton } from "./PackagesButton";
import { RoomStatusForm } from "./RoomStatusForm";

interface Data {
  space?: Space;
  rooms: Room[];
}

/** Menambah, mengubah, dan menonaktifkan room di satu space. */
export function RoomManager({ id }: { id: string }) {
  const t = useTranslations();
  const signedIn = !!useSession();
  const { toast } = useOwner();
  const [data, setData] = useState<Data | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  // Daftar blokir dimuat ulang sesudah kalender disambungkan atau dilepas.
  const [imported, setImported] = useState(0);
  const [editing, setEditing] = useState<Room | "new" | null>(null);
  const [closing, setClosing] = useState<Room | null>(null);
  const [noting, setNoting] = useState<Room | null>(null);
  const { categories, error: categoriesError } = useCategories();

  const load = useCallback(async () => {
    if (!signedIn) return;
    try {
      const space = (await api<Space[]>("/provider/spaces")).find((s) => s.id === id);
      setData({ space, rooms: space ? await api<Room[]>(`/provider/spaces/${id}/rooms`) : [] });
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [signedIn, id]);
  useEffect(() => void load(), [load]);

  if (!signedIn) return null;
  if (data && !data.space) notFound();
  const saved = (message: string) => {
    toast(message);
    setEditing(null);
    setClosing(null);
    setNoting(null);
    void load();
  };
  const space = data?.space;
  return (
    <div className="grid grid-cols-1 gap-5">
      <FormError error={error ?? categoriesError} />
      {!data && !error && <p role="status">{t("rooms.loading")}</p>}
      {data && space && (
        <>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0 px-1">
              <h2 dir="auto" className="wrap-anywhere">
                {space.title}
              </h2>
              <p role="status">{t("rooms.count", { count: data.rooms.filter((r) => r.is_active).length })}</p>
            </div>
            <button type="button" className="btn gap-2 ps-5" onClick={() => setEditing("new")}>
              <Plus className="size-5" strokeWidth={1.75} aria-hidden />
              {t("rooms.add")}
            </button>
          </div>
          <ul className="grid grid-cols-1 gap-5 md:grid-cols-2 2xl:grid-cols-3">
            {data.rooms.map((r) => (
              <RoomCard key={r.id} room={r} space={space} onEdit={() => setEditing(r)} onStatus={() => setClosing(r)} onNote={() => setNoting(r)} onSaved={saved} />
            ))}
          </ul>
          {closing && (
            <Modal title={`${t("roomStatus.status")}: ${closing.name}`} onClose={() => saved(t("roomStatus.saved", { name: closing.name }))}>
              <RoomStatusForm room={closing} space={space} onSaved={saved} />
            </Modal>
          )}
          {noting && (
            <AccessNoteModal
              title={`${t("access.title")}: ${noting.name}`}
              hint={t("access.default")}
              load={async () => (await api<{ room_id: string; note: string }[]>(`/owner/access-notes?space_id=${space.id}`)).find((n) => n.room_id === noting.id)?.note ?? ""}
              save={(note) => api("/owner/access-notes", { method: "PUT", body: { space_id: space.id, room_id: noting.id, note } })}
              onClose={() => setNoting(null)}
              onSaved={saved}
            />
          )}
          <Blackouts key={imported} space={space} rooms={data.rooms.filter((r) => r.is_active)} />
          <CalendarImport space={space} rooms={data.rooms.filter((r) => r.is_active)} onChanged={() => setImported((n) => n + 1)} />
          {editing && categories && (
            <Modal title={editing === "new" ? t("rooms.add") : t("common.editItem", { name: editing.name })} onClose={() => setEditing(null)}>
              <RoomForm room={editing === "new" ? undefined : editing} space={space} categories={categories} onSaved={saved} />
            </Modal>
          )}
        </>
      )}
    </div>
  );
}

interface CardProps {
  room: Room;
  space: Space;
  onEdit: () => void;
  onStatus: () => void;
  onNote: () => void;
  onSaved: (message: string) => void;
}

function RoomCard({ room: r, space, onEdit, onStatus, onNote, onSaved }: CardProps) {
  const t = useTranslations();
  const f = useFormat();
  const categoryName = useCategoryName();
  const { error, busy, run } = useSubmit(onSaved);
  const toggle = () =>
    void run(async () => {
      if (r.is_active) await api(`/rooms/${r.id}`, { method: "DELETE" });
      else await api(`/rooms/${r.id}`, { method: "PATCH", body: { is_active: true } });
      return t(r.is_active ? "rooms.deactivated" : "rooms.activated", { name: r.name });
    });
  return (
    <li className="glass-panel flex flex-col gap-4 p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 dir="auto" className="font-semibold wrap-anywhere">
            {r.name}
          </h3>
          <p className={`text-sm font-semibold ${categoryStyle(r.category).text}`}>{categoryName(r.category, r.category_name)}</p>
        </div>
        <span className={`shrink-0 ${r.is_active ? "badge-success" : "badge"}`}>{t(r.is_active ? "rooms.active" : "rooms.inactive")}</span>
      </div>
      <div className="mt-auto">
        <p className="text-lg font-semibold tabular-nums">{t("common.perHour", { price: f.money(r.price_per_hour, space.currency) })}</p>
        <p className="flex flex-wrap gap-x-3 text-sm">
          <span>{t("common.people", { count: r.capacity })}</span>
          {r.area_sqm !== null && <bdi className="whitespace-nowrap">{f.number(r.area_sqm)} m²</bdi>}
        </p>
      </div>
      <RoomStatusNotice room={r} timeZone={space.timezone} />
      <FormError error={error} />
      <div className="flex flex-wrap gap-2">
        <button type="button" className="btn-quiet" aria-label={t("common.editItem", { name: r.name })} onClick={onEdit}>
          {t("common.edit")}
        </button>
        <button type="button" className="btn-quiet" disabled={busy} aria-label={t(r.is_active ? "rooms.deactivateItem" : "rooms.activateItem", { name: r.name })} onClick={toggle}>
          {t(r.is_active ? "rooms.deactivate" : "rooms.activate")}
        </button>
        <button type="button" className="btn-quiet" onClick={onStatus}>
          {t("roomStatus.status")}
        </button>
        <button type="button" className="btn-quiet" onClick={onNote}>
          {t("access.title")}
        </button>
        <PricingButton room={r} onSaved={onSaved} />
        <PackagesButton room={r} />
        <CalendarSync room={r} />
      </div>
    </li>
  );
}

function RoomForm({ room, space, categories, onSaved }: { room?: Room; space: Space; categories: Category[]; onSaved: (message: string) => void }) {
  const t = useTranslations();
  const [draft, setDraft] = useState(() => (room ? draftOf(room) : emptyRoom((categories.find((c) => c.slug === space.category_slug) ?? categories[0])?.slug ?? "")));
  const { error, busy, run } = useSubmit(onSaved);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const body = {
      ...roomBody(draft),
      description: String(data.get("description") ?? ""),
      min_duration_hours: Number(data.get("min_duration_hours")),
      duration_step_hours: Number(data.get("duration_step_hours")),
      buffer_minutes: Number(data.get("buffer_minutes")),
    };
    void run(async () => {
      await api(room ? `/rooms/${room.id}` : `/spaces/${space.id}/rooms`, { method: room ? "PATCH" : "POST", body });
      return t("rooms.saved", { name: body.name });
    });
  }

  // Room baru mengikuti aturan durasi yang sudah berlaku di space ini.
  const rules = room ?? space;
  const number = (name: "min_duration_hours" | "duration_step_hours" | "buffer_minutes", label: string, props: ComponentProps<"input">) => (
    <label className="field">
      {label}
      <input name={name} type="number" required defaultValue={rules[name]} className="glass-input" {...props} />
    </label>
  );
  return (
    <form onSubmit={submit} className="grid gap-4">
      <RoomFields value={draft} onChange={setDraft} categories={categories} room={room} currency={space.currency} />
      <label className="field">
        {t("rooms.description")}
        <textarea name="description" rows={2} maxLength={10000} defaultValue={room?.description} className="glass-input" />
      </label>
      <div className="grid grid-cols-1 items-end gap-4 min-[420px]:grid-cols-3">
        {number("min_duration_hours", t("spaces.minDuration"), { min: 1, max: 24 })}
        {number("duration_step_hours", t("spaces.step"), { min: 1, max: 24 })}
        {number("buffer_minutes", t("spaces.buffer"), { min: 0, max: 240 })}
      </div>
      {room && <p className="text-sm">{t("spaces.hoursNote")}</p>}
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy}>
        {t("common.save")}
      </button>
    </form>
  );
}
