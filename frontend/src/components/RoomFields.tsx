import { useTranslations } from "next-intl";
import type { ComponentProps } from "react";
import { SYMBOL, type Currency } from "@/lib/money";
import type { Category, Room } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";

/** Isian formulir room; angkanya masih teks. */
export interface RoomDraft {
  name: string;
  category: string;
  area_sqm: string;
  capacity: string;
  price_per_hour: string;
}

export const emptyRoom = (category: string): RoomDraft => ({ name: "", category, area_sqm: "", capacity: "", price_per_hour: "" });

export const draftOf = (r: Room): RoomDraft => ({
  name: r.name,
  category: r.category,
  area_sqm: r.area_sqm?.toString() ?? "",
  capacity: String(r.capacity),
  price_per_hour: String(r.price_per_hour),
});

export const roomBody = (d: RoomDraft) => ({
  name: d.name.trim(),
  category: d.category,
  area_sqm: d.area_sqm ? Number(d.area_sqm) : null,
  capacity: Number(d.capacity),
  price_per_hour: Number(d.price_per_hour),
});

interface Props {
  value: RoomDraft;
  onChange: (value: RoomDraft) => void;
  categories: Category[];
  currency: Currency;
}

export function RoomFields({ value, onChange, categories, currency }: Props) {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const field = (key: keyof RoomDraft, label: string, props: ComponentProps<"input"> = {}) => (
    <label className="field">
      {label}
      <input required value={value[key]} onChange={(e) => onChange({ ...value, [key]: e.target.value })} className="glass-input" {...props} />
    </label>
  );
  return (
    <div className="grid grid-cols-1 items-end gap-4 min-[420px]:grid-cols-2">
      {field("name", t("rooms.name"), { minLength: 2, maxLength: 120, placeholder: t("rooms.nameExample") })}
      <label className="field">
        {t("common.category")}
        <select required value={value.category} onChange={(e) => onChange({ ...value, category: e.target.value })} className="glass-input">
          {categories.map((c) => (
            <option key={c.id} value={c.slug}>
              {categoryName(c.slug, c.name)}
            </option>
          ))}
        </select>
      </label>
      {field("capacity", t("spaces.capacity"), { type: "number", min: 1 })}
      {field("area_sqm", t("rooms.area"), { type: "number", min: 0.01, step: "0.01", required: false })}
      {field("price_per_hour", t("spaces.price", { currency: SYMBOL[currency] }), { type: "number", min: 1 })}
    </div>
  );
}
