"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { slugify } from "@/lib/blog";
import { CATEGORY_ICONS, hasBuiltInName } from "@/lib/categories";
import type { AdminCategory } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

const SLUG_LENGTH = 64;
const toSlug = (name: string) => slugify(name).slice(0, SLUG_LENGTH).replace(/-$/, "");

interface Props {
  /** Kosong berarti kategori baru. */
  item?: AdminCategory;
  onClose: () => void;
  onSaved: (message: string) => void;
}

export function CategoryForm({ item, onClose, onSaved }: Props) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onSaved);
  const [name, setName] = useState(item?.name ?? "");
  // null berarti slug masih mengikuti nama.
  const [typedSlug, setTypedSlug] = useState<string | null>(item?.slug ?? null);
  const [icon, setIcon] = useState(item?.icon ?? "shapes");
  const slug = typedSlug ?? toSlug(name);

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      await (item
        ? api(`/admin/categories/${item.id}`, { method: "PATCH", body: { name, icon } })
        : api("/admin/categories", { method: "POST", body: { name, slug, icon } }));
      return t("categoryAdmin.saved", { name: name.trim() });
    });
  }

  return (
    <Modal title={t(item ? "categoryAdmin.edit" : "categoryAdmin.add")} onClose={onClose}>
      <form onSubmit={submit} className="grid grid-cols-1 gap-4">
        <div className="grid gap-2">
          <label className="field">
            {t("categoryAdmin.name")}
            <input dir="auto" value={name} required minLength={2} maxLength={100} onChange={(e) => setName(e.target.value)} className="glass-input" />
          </label>
          <p className="field-hint">{t(item && hasBuiltInName(item.slug, item.name) ? "categoryAdmin.nameBuiltIn" : "categoryAdmin.nameHint")}</p>
        </div>
        <div className="grid gap-2">
          <label className="field">
            {t("categoryAdmin.slug")}
            <input
              dir="ltr"
              value={slug}
              required
              readOnly={!!item}
              maxLength={SLUG_LENGTH}
              pattern="[a-z0-9]+(-[a-z0-9]+)*"
              onChange={(e) => setTypedSlug(e.target.value || null)}
              className="glass-input read-only:opacity-60"
            />
          </label>
          <p className="field-hint">{t(item ? "categoryAdmin.slugFixed" : "categoryAdmin.slugHint")}</p>
        </div>
        <fieldset className="min-w-0">
          <legend className="field-label mb-2">{t("categoryAdmin.icon")}</legend>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(2.75rem,1fr))] gap-2">
            {Object.entries(CATEGORY_ICONS).map(([key, Icon]) => (
              <label
                key={key}
                title={key}
                className="glass-pill grid h-11 cursor-pointer place-items-center rounded-2xl transition-all duration-300 hover:bg-white/90 has-checked:border-transparent has-checked:bg-brand has-checked:text-on-brand has-focus-visible:outline-3 has-focus-visible:outline-brand dark:not-has-checked:hover:bg-white/15"
              >
                <input type="radio" name="icon" value={key} aria-label={key} checked={icon === key} onChange={() => setIcon(key)} className="sr-only" />
                <Icon className="size-5" strokeWidth={1.75} aria-hidden />
              </label>
            ))}
          </div>
        </fieldset>
        <FormError error={error} />
        <div className="flex flex-wrap justify-end gap-2">
          <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
            {t("common.cancel")}
          </button>
          <button className="btn" disabled={busy}>
            {t("common.save")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
