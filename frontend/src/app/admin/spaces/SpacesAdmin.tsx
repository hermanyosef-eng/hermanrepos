"use client";

import { useCallback, useRef, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { LocationForm } from "@/components/LocationForm";
import { Modal } from "@/components/Modal";
import { Pills } from "@/components/Pills";
import { SearchField } from "@/components/SearchField";
import { MediaForm } from "@/components/SpaceMedia";
import { api, apiPage } from "@/lib/api";
import type { LandingTile, Space } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { useSubmit } from "@/lib/useSubmit";
import { useCategoryName } from "@/lib/useCategoryName";
import { ROW } from "../row";

/** Sama dengan pageSize di adminSpaces (space-service). */
const PAGE_SIZE = 20;
const STATUSES = ["", "pending", "live", "paused", "hidden", "down"] as const;

export function SpacesAdmin() {
  const session = useAdminSession();
  return session && <Content />;
}

function Content() {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const [data, setData] = useState<{ spaces: Space[]; total: number; tiles: LandingTile[] } | null>(null);
  const [locating, setLocating] = useState<Space | null>(null);
  const [editingMedia, setEditingMedia] = useState<Space | null>(null);
  const [takingDown, setTakingDown] = useState<Space | null>(null);
  const [filter, setFilter] = useState({ q: "", status: "", page: 1 });
  const search = useCallback((q: string) => setFilter((now) => (now.q === q ? now : { ...now, q, page: 1 })), []);
  const latest = useRef(0);
  const load = useCallback(async () => {
    const turn = ++latest.current;
    const query = new URLSearchParams({ q: filter.q, status: filter.status, page: String(filter.page) });
    const [{ items: spaces, total }, tiles] = await Promise.all([apiPage<Space>(`/admin/spaces?${query}`), api<LandingTile[]>("/admin/landing-tiles")]);
    if (turn !== latest.current) return; // Pencarian yang lebih baru sudah berjalan.
    if (spaces.length === 0 && filter.page > 1) setFilter({ ...filter, page: filter.page - 1 }); // Isi halaman terakhir baru saja habis.
    else setData({ spaces, total, tiles });
  }, [filter]);
  const { error, run, send } = useAdminActions(load);
  const onLanding = new Set(data?.tiles.map((tile) => tile.space_id));

  return (
    <div className="grid grid-cols-1 gap-5">
      <SearchField label={t("admin.searchSpaces")} placeholder={t("admin.searchSpacesHint")} onSearch={search} />
      <Pills
        label={t("admin.filterStatus")}
        items={STATUSES.map((value) => ({ value, label: t(`admin.status-${value || "all"}`) }))}
        value={filter.status}
        onChange={(status) => setFilter({ ...filter, status, page: 1 })}
      />
      <FormError error={error} />
      {!data && !error && <p role="status">{t("admin.loading")}</p>}
      {locating && (
        <Modal title={t("admin.locationOf", { title: locating.title })} onClose={() => setLocating(null)}>
          <LocationForm
            space={locating}
            path={`/admin/spaces/${locating.id}/location`}
            onSaved={async () => {
              setLocating(null);
              await run();
            }}
          />
        </Modal>
      )}
      {editingMedia && (
        <Modal title={t("admin.mediaOf", { title: editingMedia.title })} onClose={() => setEditingMedia(null)}>
          <MediaForm
            space={editingMedia}
            path={`/admin/spaces/${editingMedia.id}/media`}
            onSaved={async () => {
              setEditingMedia(null);
              await run();
            }}
          />
        </Modal>
      )}
      {takingDown && (
        <TakedownModal
          space={takingDown}
          onClose={() => setTakingDown(null)}
          onDone={async () => {
            setTakingDown(null);
            await run();
          }}
        />
      )}
      {data && (
        <ul className="glass-panel px-6 py-2 sm:px-8">
          {data.spaces.length === 0 && <li className="py-4">{t(filter.q || filter.status ? "admin.noMatches" : "admin.noSpaces")}</li>}
          {data.spaces.map((s) => (
            <li key={s.id} className={ROW}>
              <div>
                <h2 className="text-base">{s.title}</h2>
                <p>
                  {t(!s.is_active ? "admin.spacePending" : s.is_available ? "admin.spaceLive" : s.is_paused ? "admin.spacePaused" : "admin.spaceHidden", {
                    place: t("space.categoryIn", { category: categoryName(s.category_slug, s.category_name), city: s.location_city }),
                  })}
                </p>
                {s.takedown_reason && <p className="wrap-anywhere">{t("admin.takenDownFor", { reason: s.takedown_reason })}</p>}
              </div>
              <div className="flex flex-wrap gap-2">
                <button type="button" className="btn-quiet" aria-label={t("admin.editLocationOf", { title: s.title })} onClick={() => setLocating(s)}>
                  {t("spaces.editLocation")}
                </button>
                <button type="button" className="btn-quiet" aria-label={t("admin.editMediaOf", { title: s.title })} onClick={() => setEditingMedia(s)}>
                  {t("spaces.editMedia")}
                </button>
                {s.is_active && !onLanding.has(s.id) && (
                  <button
                    type="button"
                    className="btn-quiet"
                    onClick={() => void send("PUT", "/admin/landing-tiles", { space_id: s.id, order_index: data.tiles.length + 1 })}
                  >
                    {t("admin.showOnLanding")}
                  </button>
                )}
                {s.is_active ? (
                  <button type="button" className="btn-quiet" aria-label={t("admin.takeDownOf", { title: s.title })} onClick={() => setTakingDown(s)}>
                    {t("admin.takeDown")}
                  </button>
                ) : (
                  <button type="button" className="btn-quiet" onClick={() => void send("PATCH", `/admin/spaces/${s.id}`, { is_active: true })}>
                    {t("admin.approve")}
                  </button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
      {data && <Pager page={filter.page} total={data.total} onPage={(page) => setFilter({ ...filter, page })} />}
    </div>
  );
}

/** Menurunkan space mematikan tempat usaha orang, jadi harus ada alasannya dan pemiliknya dikabari. */
function TakedownModal({ space, onClose, onDone }: { space: Space; onClose: () => void; onDone: () => Promise<void> }) {
  const t = useTranslations("admin");
  const common = useTranslations("common");
  const { error, busy, run } = useSubmit(() => void onDone());
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const reason = String(new FormData(e.currentTarget).get("reason"));
    void run(async () => {
      await api(`/admin/spaces/${space.id}`, { method: "PATCH", body: { is_active: false, reason } });
      return "";
    });
  }
  return (
    <Modal title={t("takeDownOf", { title: space.title })} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <p>{t("takeDownNote")}</p>
        <label className="field">
          {t("takeDownReason")}
          <textarea name="reason" rows={3} required minLength={5} maxLength={500} dir="auto" className="glass-input" />
          <span className="field-hint">{t("takeDownHint")}</span>
        </label>
        <FormError error={error} />
        <div className="flex flex-wrap gap-3">
          <button className="btn-danger" disabled={busy}>
            {t("takeDown")}
          </button>
          <button type="button" className="btn-quiet px-6" onClick={onClose}>
            {common("cancel")}
          </button>
        </div>
      </form>
    </Modal>
  );
}

function Pager({ page, total, onPage }: { page: number; total: number; onPage: (page: number) => void }) {
  const t = useTranslations("admin");
  const pages = Math.max(Math.ceil(total / PAGE_SIZE), 1);
  return (
    <nav aria-label={t("pages")} className="flex flex-wrap items-center justify-between gap-3 px-1">
      <p role="status">{t("pageOf", { page, pages, total })}</p>
      {pages > 1 && (
        <div className="flex gap-2">
          <button type="button" className="btn-quiet" disabled={page <= 1} onClick={() => onPage(page - 1)}>
            {t("previousPage")}
          </button>
          <button type="button" className="btn-quiet" disabled={page >= pages} onClick={() => onPage(page + 1)}>
            {t("nextPage")}
          </button>
        </div>
      )}
    </nav>
  );
}
