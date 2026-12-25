"use client";

import { ArrowDown, ArrowUp, Plus } from "lucide-react";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { BANNER_BADGE, bannerStatus, isExpired } from "@/lib/banners";
import type { AdminBanner, BannerList } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { BannerForm } from "./BannerForm";

export function BannersAdmin() {
  const session = useAdminSession();
  return session && <Content />;
}

const PATH = "/admin/banners";

function Content() {
  const t = useTranslations();
  const [data, setData] = useState<BannerList | null>(null);
  const [editing, setEditing] = useState<AdminBanner | "new" | null>(null);
  const [deleting, setDeleting] = useState<AdminBanner | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => setData(await api<BannerList>(PATH)), []);
  const { error, run } = useAdminActions(load);
  const now = Date.now();

  async function act(action: () => Promise<unknown>) {
    setBusy(true);
    await run(action);
    setBusy(false);
  }

  /** Menukar dua banner bersebelahan, lalu menyimpan urutan yang berubah saja. */
  function move(from: number, to: number) {
    const list = [...(data?.banners ?? [])];
    [list[from], list[to]] = [list[to], list[from]];
    void act(async () => {
      for (const [i, b] of list.entries()) {
        if (b.display_order !== i) await api(`${PATH}/${b.id}`, { method: "PATCH", body: { display_order: i } });
      }
    });
  }

  return (
    <div className="grid gap-5">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("admin.loading")}</p>}
      {data && (
        <>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p role="status" className="text-lg font-semibold">
              {t("banners.quota", { active: data.active_count, max: data.max_active })}
            </p>
            <button type="button" className="btn gap-2" onClick={() => setEditing("new")}>
              <Plus className="size-5" strokeWidth={1.75} aria-hidden />
              {t("banners.add")}
            </button>
          </div>
          {data.banners.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("banners.empty")}</p>}
          <ul className="grid gap-4">
            {data.banners.map((b, i) => {
              const status = bannerStatus(b, now);
              return (
              <li key={b.id} className="glass-panel grid gap-4 p-4 md:grid-cols-[15rem_1fr] md:items-center">
                <img
                  src={b.image_url}
                  alt=""
                  loading="lazy"
                  className={`aspect-[3/1] w-full rounded-2xl object-cover transition-opacity duration-300 ${status === "active" || status === "scheduled" ? "" : "opacity-45"}`}
                />
                <div className="grid min-w-0 gap-3">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="min-w-0 flex-1 basis-48">
                      <h2 dir="auto" className="wrap-anywhere">
                        {b.title}
                      </h2>
                      <p className="text-sm wrap-anywhere text-zinc-600 dark:text-zinc-300">
                        <span className="block">{t(`banners.category-${b.category}`)}</span>
                        {b.link_url ? t.rich("banners.clickable", { link: () => <bdi dir="ltr">{b.link_url}</bdi> }) : t("banners.notClickable")}
                      </p>
                      <Schedule banner={b} />
                      <span className={`mt-2 ${BANNER_BADGE[status]}`}>{t(`banners.status-${status}`)}</span>
                    </div>
                    <Toggle
                      label={t("banners.show", { title: b.title })}
                      on={b.is_active}
                      disabled={busy}
                      onClick={() => void act(() => api(`${PATH}/${b.id}`, { method: "PATCH", body: { is_active: !b.is_active } }))}
                    />
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <button type="button" className="btn-quiet size-11 p-0" aria-label={t("banners.moveUp", { title: b.title })} disabled={busy || i === 0} onClick={() => move(i, i - 1)}>
                      <ArrowUp className="size-5" strokeWidth={1.75} aria-hidden />
                    </button>
                    <button
                      type="button"
                      className="btn-quiet size-11 p-0"
                      aria-label={t("banners.moveDown", { title: b.title })}
                      disabled={busy || i === data.banners.length - 1}
                      onClick={() => move(i, i + 1)}
                    >
                      <ArrowDown className="size-5" strokeWidth={1.75} aria-hidden />
                    </button>
                    <button type="button" className="btn-quiet" aria-label={t("common.editItem", { name: b.title })} onClick={() => setEditing(b)}>
                      {t("common.edit")}
                    </button>
                    <button
                      type="button"
                      className="btn-quiet text-danger dark:text-danger-soft"
                      aria-label={t("common.deleteItem", { name: b.title })}
                      onClick={() => setDeleting(b)}
                    >
                      {t("common.delete")}
                    </button>
                  </div>
                </div>
              </li>
              );
            })}
          </ul>
          {editing && (
            <BannerForm
              banner={editing === "new" ? undefined : editing}
              full={data.active_count >= data.max_active}
              onClose={() => setEditing(null)}
              onSaved={() => {
                setEditing(null);
                void run();
              }}
            />
          )}
          {deleting && (
            <Modal title={t("banners.deleteTitle")} onClose={() => setDeleting(null)}>
              <p className="wrap-anywhere">{t("banners.deleteNote", { title: deleting.title })}</p>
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
        </>
      )}
    </div>
  );
}

/** Jadwal tayang, menurut jam di perangkat admin. */
function Schedule({ banner }: { banner: AdminBanner }) {
  const t = useTranslations("banners");
  const f = useFormat();
  if (!banner.starts_at && !banner.ends_at) return null;
  const ended = isExpired(banner, Date.now());
  return (
    <p className={`text-sm ${ended ? "text-rose-700 dark:text-rose-300" : "text-zinc-600 dark:text-zinc-300"}`}>
      {ended && banner.ends_at ? (
        t("ended", { time: f.fullTime(banner.ends_at) })
      ) : (
        <>
          {banner.starts_at && <span className="block">{t("from", { time: f.fullTime(banner.starts_at) })}</span>}
          {banner.ends_at && <span className="block">{t("until", { time: f.fullTime(banner.ends_at) })}</span>}
        </>
      )}
    </p>
  );
}

interface ToggleProps {
  label: string;
  on: boolean;
  disabled: boolean;
  onClick: () => void;
}

function Toggle({ label, on, disabled, onClick }: ToggleProps) {
  return (
    <button type="button" role="switch" aria-checked={on} aria-label={label} disabled={disabled} onClick={onClick} className="flex min-h-11 items-center">
      <span aria-hidden className={`flex h-7 w-12 rounded-full p-1 transition-colors duration-300 ${on ? "bg-emerald-600 dark:bg-emerald-400" : "bg-zinc-500/50"}`}>
        <span className={`size-5 rounded-full bg-white shadow-sm transition-transform duration-300 dark:bg-ink ${on ? "translate-x-5 rtl:-translate-x-5" : ""}`} />
      </span>
    </button>
  );
}
