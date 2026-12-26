"use client";

import { ArrowDown, ArrowUp, Plus } from "lucide-react";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { Success } from "@/components/Success";
import { Toggle } from "@/components/Toggle";
import { api } from "@/lib/api";
import { categoryIcon, categoryStyle, OTHER } from "@/lib/categories";
import type { AdminCategory } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { useCategoryName } from "@/lib/useCategoryName";
import { CategoryForm } from "./CategoryForm";

const PATH = "/admin/categories";

/** Kategori yang dipakai halaman utama, filter Explore, serta formulir space dan room. */
export function CategoriesAdmin() {
  return useAdminSession() && <Manager />;
}

function Manager() {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const [items, setItems] = useState<AdminCategory[] | null>(null);
  const [editing, setEditing] = useState<AdminCategory | "new" | null>(null);
  const [deleting, setDeleting] = useState<AdminCategory | null>(null);
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<string | null>(null);
  const load = useCallback(async () => setItems(await api<AdminCategory[]>(PATH)), []);
  const { error, run } = useAdminActions(load);
  /** "Lainnya" selalu di urutan terakhir, jadi tidak ikut diurutkan. */
  const sortable = (items ?? []).filter((c) => c.slug !== OTHER);

  async function act(action: () => Promise<unknown>) {
    setBusy(true);
    setDone(null);
    await run(action);
    setBusy(false);
  }
  const patch = (item: AdminCategory, body: Partial<AdminCategory>) => act(() => api(`${PATH}/${item.id}`, { method: "PATCH", body }));

  /** Menukar dua kategori bersebelahan, lalu menyimpan urutan yang berubah saja. */
  function move(from: number, to: number) {
    const list = [...sortable];
    [list[from], list[to]] = [list[to], list[from]];
    void act(async () => {
      for (const [i, item] of list.entries()) {
        if (item.display_order !== i + 1) await api(`${PATH}/${item.id}`, { method: "PATCH", body: { display_order: i + 1 } });
      }
    });
  }

  return (
    <section aria-label={t("meta.adminCategories")} className="grid grid-cols-1 gap-4">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("categoryAdmin.intro")}</p>
        <button type="button" className="btn gap-2" onClick={() => setEditing("new")}>
          <Plus className="size-5" strokeWidth={1.75} aria-hidden />
          {t("categoryAdmin.add")}
        </button>
      </div>
      <FormError error={error} />
      <Success>{done}</Success>
      {!items && !error && <p role="status">{t("pages.loading")}</p>}
      <ul className="grid grid-cols-1 gap-3">
        {items?.map((item, i) => {
          const Icon = categoryIcon(item.icon);
          const name = categoryName(item.slug, item.name);
          const fixed = item.slug === OTHER;
          return (
            <li key={item.id} className="glass-panel flex flex-wrap items-center gap-x-6 gap-y-3 p-4 sm:px-5">
              <div className={`flex min-w-0 flex-1 basis-56 items-center gap-3 ${item.is_active ? "" : "opacity-60"}`}>
                <span className={`grid size-11 shrink-0 place-items-center rounded-2xl ${categoryStyle(item.slug).tint}`}>
                  <Icon className="size-5" strokeWidth={1.75} aria-hidden />
                </span>
                <div className="min-w-0">
                  <p dir="auto" className="font-semibold wrap-anywhere">
                    {name}
                  </p>
                  <p className="text-sm wrap-anywhere text-zinc-600 dark:text-zinc-300">
                    <bdi>{item.slug}</bdi>
                  </p>
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-x-6 gap-y-1 text-sm font-semibold">
                <span className="flex items-center gap-2">
                  <Toggle
                    label={t("categoryAdmin.highlightItem", { name })}
                    on={item.is_highlighted}
                    disabled={busy}
                    onClick={() => void patch(item, { is_highlighted: !item.is_highlighted })}
                  />
                  <span aria-hidden>{t("categoryAdmin.highlight")}</span>
                </span>
                <span className="flex items-center gap-2">
                  <Toggle label={t("categoryAdmin.activeItem", { name })} on={item.is_active} disabled={busy || fixed} onClick={() => void patch(item, { is_active: !item.is_active })} />
                  <span aria-hidden>{t("categoryAdmin.active")}</span>
                </span>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {!fixed && (
                  <>
                    <button type="button" className="btn-quiet size-11 p-0" aria-label={t("banners.moveUp", { title: name })} disabled={busy || i === 0} onClick={() => move(i, i - 1)}>
                      <ArrowUp className="size-5" strokeWidth={1.75} aria-hidden />
                    </button>
                    <button
                      type="button"
                      className="btn-quiet size-11 p-0"
                      aria-label={t("banners.moveDown", { title: name })}
                      disabled={busy || i === sortable.length - 1}
                      onClick={() => move(i, i + 1)}
                    >
                      <ArrowDown className="size-5" strokeWidth={1.75} aria-hidden />
                    </button>
                  </>
                )}
                <button type="button" className="btn-quiet" aria-label={t("common.editItem", { name })} onClick={() => setEditing(item)}>
                  {t("common.edit")}
                </button>
                {!fixed && (
                  <button type="button" className="btn-quiet text-danger dark:text-danger-soft" aria-label={t("common.deleteItem", { name })} onClick={() => setDeleting(item)}>
                    {t("common.delete")}
                  </button>
                )}
              </div>
              {fixed && <p className="basis-full text-sm text-zinc-600 dark:text-zinc-300">{t("categoryAdmin.fixed")}</p>}
            </li>
          );
        })}
      </ul>
      {editing && (
        <CategoryForm
          item={editing === "new" ? undefined : editing}
          onClose={() => setEditing(null)}
          onSaved={(message) => {
            setEditing(null);
            setDone(message);
            void run();
          }}
        />
      )}
      {deleting && (
        <Modal title={t("categoryAdmin.deleteTitle")} onClose={() => setDeleting(null)}>
          <p className="wrap-anywhere">{t("categoryAdmin.deleteNote", { name: categoryName(deleting.slug, deleting.name) })}</p>
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={() => setDeleting(null)}>
              {t("common.cancel")}
            </button>
            <button
              type="button"
              className="btn-danger"
              onClick={() => {
                setDeleting(null);
                void act(() => api(`${PATH}/${deleting.id}`, { method: "DELETE" }));
              }}
            >
              {t("common.delete")}
            </button>
          </div>
        </Modal>
      )}
    </section>
  );
}
