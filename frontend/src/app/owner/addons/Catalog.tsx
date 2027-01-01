"use client";

import { useCallback, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { AddonImage } from "@/components/AddonImage";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { OrderQueue } from "./OrderQueue";
import { toWebp } from "@/lib/toWebp";
import type { Addon, Media, Space } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useUploads } from "@/lib/useUploads";
import { checkMedia } from "@/lib/upload";

const PATH = "/provider/addons";
const CATEGORIES = ["music_gear", "photo_gear", "food_beverage", "games_equipment", "other"] as const;
const TYPES = ["rent", "buy"] as const;
const UNITS = ["per_item", "per_hour", "per_booking"] as const;

export function Catalog() {
  const t = useTranslations("addons");
  const f = useFormat();
  const [data, setData] = useState<{ items: Addon[]; currencies: string[] } | null>(null);
  const [editing, setEditing] = useState<Addon | "new" | null>(null);
  const load = useCallback(async () => {
    const [items, spaces] = await Promise.all([api<Addon[]>(PATH), api<Space[]>("/provider/spaces")]);
    setData({ items, currencies: [...new Set(spaces.map((s) => s.currency))] });
  }, []);
  const { error } = useAdminActions(load);

  return (
    <div className="grid grid-cols-1 gap-5">
      <OrderQueue />
      <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("catalogHint")}</p>
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && (
        <>
          <button type="button" className="btn w-fit" onClick={() => setEditing("new")}>
            {t("add")}
          </button>
          {data.items.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("empty")}</p>}
          <ul className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {data.items.map((a) => (
              <li key={a.id} className="glass-panel grid content-start gap-2 p-5">
                <AddonImage url={a.image_url} category={a.category} className="h-32 w-full" />
                <p dir="auto" className="wrap-anywhere text-lg font-semibold">{a.name}</p>
                <p className="text-sm text-zinc-600 dark:text-zinc-300">
                  {t(`category-${a.category}`)} · {t(`type-${a.addon_type}`)}
                </p>
                <p>
                  <bdi className="font-semibold">{f.money(a.base_price, a.currency)}</bdi> {t(`unit-${a.pricing_unit}`)}
                </p>
                {a.pay_at_venue && <p className="text-sm font-semibold">{t("venue")}</p>}
                {a.stock_qty != null && <p className="text-sm">{t("available", { count: a.stock_qty })}</p>}
                {!a.is_active && <p className="text-sm font-semibold text-rose-700 dark:text-rose-300">{t("inactive")}</p>}
                <button type="button" className="btn-quiet w-fit" onClick={() => setEditing(a)} aria-label={`${t("edit")}: ${a.name}`}>
                  {t("edit")}
                </button>
              </li>
            ))}
          </ul>
          {editing && (
            <AddonForm
              addon={editing === "new" ? undefined : editing}
              currencies={data.currencies.length ? data.currencies : ["IDR"]}
              onClose={() => setEditing(null)}
              onSaved={() => {
                setEditing(null);
                void load();
              }}
            />
          )}
        </>
      )}
    </div>
  );
}

function AddonForm({ addon, currencies, onClose, onSaved }: { addon?: Addon; currencies: string[]; onClose: () => void; onSaved: () => void }) {
  const t = useTranslations("addons");
  const uploads = useUploads<Media>("/provider/media", { check: (file) => checkMedia(file, "image"), prepare: toWebp });
  const [busy, setBusy] = useState(false);
  const { error, send } = useAdminActions(async () => undefined);
  const image = uploads.results[0]?.url ?? addon?.image_url ?? "";
  const uploading = uploads.items.some((i) => i.status !== "done" && i.status !== "error");

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    setBusy(true);
    const ok = await send(addon ? "PATCH" : "POST", addon ? `${PATH}/${addon.id}` : PATH, {
      name: form.get("name"),
      description: form.get("description"),
      category: form.get("category"),
      addon_type: form.get("addon_type"),
      pricing_unit: form.get("pricing_unit"),
      currency: form.get("currency"),
      base_price: Number(form.get("base_price")),
      image_url: image,
      stock_qty: form.get("stock_qty") ? Number(form.get("stock_qty")) : null,
      pay_at_venue: form.get("pay_at_venue") === "on",
      is_active: form.get("is_active") === "on",
    });
    setBusy(false);
    if (ok) onSaved();
  }

  const select = (name: "category" | "addon_type" | "pricing_unit" | "currency", label: string, values: readonly string[], value: string | undefined, text: (v: string) => string) => (
    <label className="field">
      {label}
      <select name={name} defaultValue={value ?? values[0]} className="glass-input">
        {values.map((v) => (
          <option key={v} value={v}>
            {text(v)}
          </option>
        ))}
      </select>
    </label>
  );

  return (
    <Modal title={t(addon ? "edit" : "add")} onClose={onClose}>
      <form onSubmit={save} className="grid gap-3">
        <label className="field">
          {t("name")}
          <input name="name" defaultValue={addon?.name} required minLength={2} maxLength={120} dir="auto" className="glass-input" />
        </label>
        <label className="field">
          {t("description")}
          <textarea name="description" defaultValue={addon?.description} maxLength={500} dir="auto" className="glass-input" />
        </label>
        {select("category", t("category"), CATEGORIES, addon?.category, (v) => t(`category-${v as (typeof CATEGORIES)[number]}`))}
        {select("addon_type", t("type"), TYPES, addon?.addon_type, (v) => t(`type-${v as (typeof TYPES)[number]}`))}
        {select("pricing_unit", t("unit"), UNITS, addon?.pricing_unit, (v) => t(`unit-${v as (typeof UNITS)[number]}`))}
        {select("currency", t("currency"), currencies, addon?.currency, (v) => v)}
        <label className="field">
          {t("price")}
          <input name="base_price" type="number" defaultValue={addon?.base_price} required min={0} max={1_000_000_000} className="glass-input" />
        </label>
        <label className="field">
          {t("quantity")}
          <input name="stock_qty" type="number" defaultValue={addon?.stock_qty ?? ""} min={0} max={100_000} placeholder={t("unlimited")} className="glass-input" />
          <span className="text-sm font-normal normal-case text-zinc-600 dark:text-zinc-300">{t("quantityHint")}</span>
        </label>
        <label className="field">
          {t("image")}
          <input
            type="file"
            accept="image/*"
            className="glass-input"
            onChange={(e) => {
              uploads.clear();
              uploads.add(Array.from(e.target.files ?? []).slice(0, 1));
            }}
          />
        </label>
        {image && (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={image} alt="" className="h-32 w-full rounded-2xl object-cover" />
        )}
        <label className="flex items-start gap-3">
          <input name="pay_at_venue" type="checkbox" defaultChecked={addon?.pay_at_venue} className="mt-1 size-5" />
          {t("payAtVenue")}
        </label>
        <label className="flex items-start gap-3">
          <input name="is_active" type="checkbox" defaultChecked={addon?.is_active ?? true} className="mt-1 size-5" />
          {t("active")}
        </label>
        <FormError error={uploads.items[0]?.error ?? error} />
        <button className="btn" disabled={busy || uploading}>
          {t("save")}
        </button>
      </form>
    </Modal>
  );
}
