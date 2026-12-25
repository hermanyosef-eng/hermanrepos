"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { LocationForm } from "@/components/LocationFields";
import { Modal } from "@/components/Modal";
import { MediaForm } from "@/components/SpaceMedia";
import { api } from "@/lib/api";
import type { LandingTile, Space } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { useCategoryName } from "@/lib/useCategoryName";
import { ROW } from "../row";

export function SpacesAdmin() {
  const session = useAdminSession();
  return session && <Content token={session.access_token} />;
}

function Content({ token }: { token: string }) {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const [data, setData] = useState<{ spaces: Space[]; tiles: LandingTile[] } | null>(null);
  const [locating, setLocating] = useState<Space | null>(null);
  const [editingMedia, setEditingMedia] = useState<Space | null>(null);
  const load = useCallback(async () => {
    const [spaces, tiles] = await Promise.all([api<Space[]>("/admin/spaces", { token }), api<LandingTile[]>("/admin/landing-tiles", { token })]);
    setData({ spaces, tiles });
  }, [token]);
  const { error, run, send } = useAdminActions(token, load);
  const onLanding = new Set(data?.tiles.map((tile) => tile.space_id));

  return (
    <div className="grid gap-5">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("admin.loading")}</p>}
      {locating && (
        <Modal title={t("admin.locationOf", { title: locating.title })} onClose={() => setLocating(null)}>
          <LocationForm
            space={locating}
            path={`/admin/spaces/${locating.id}/location`}
            token={token}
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
            token={token}
            onSaved={async () => {
              setEditingMedia(null);
              await run();
            }}
          />
        </Modal>
      )}
      {data && (
        <ul className="glass-panel px-6 py-2 sm:px-8">
          {data.spaces.length === 0 && <li className="py-4">{t("admin.noSpaces")}</li>}
          {data.spaces.map((s) => (
            <li key={s.id} className={ROW}>
              <div>
                <h2 className="text-base">{s.title}</h2>
                <p>
                  {t(!s.is_active ? "admin.spacePending" : s.is_available ? "admin.spaceLive" : "admin.spaceHidden", {
                    place: t("space.categoryIn", { category: categoryName(s.category_slug, s.category_name), city: s.location_city }),
                  })}
                </p>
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
                <button type="button" className="btn-quiet" onClick={() => void send("PATCH", `/admin/spaces/${s.id}`, { is_active: !s.is_active })}>
                  {s.is_active ? t("admin.takeDown") : t("admin.approve")}
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
