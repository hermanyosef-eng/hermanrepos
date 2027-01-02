"use client";

import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import type { LandingTile } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { useConfirm } from "@/lib/useConfirm";
import { ROW } from "../row";

export function LandingAdmin() {
  const session = useAdminSession();
  return session && <Content />;
}

function Content() {
  const t = useTranslations();
  const [tiles, setTiles] = useState<LandingTile[] | null>(null);
  const load = useCallback(async () => setTiles(await api<LandingTile[]>("/admin/landing-tiles")), []);
  const { error, send } = useAdminActions(load);
  const { ask, dialog } = useConfirm();

  function resize(resized: LandingTile, size: string) {
    const [col_span, row_span] = size.split("x").map(Number);
    const { space: _space, ...tile } = resized;
    void send("PUT", "/admin/landing-tiles", { ...tile, col_span, row_span });
  }

  return (
    <div className="grid gap-5">
      {dialog}
      <FormError error={error} />
      {!tiles && !error && <p role="status">{t("admin.loading")}</p>}
      {tiles && (
        <>
          <section className="glass-panel p-6 sm:p-8">
            <h2 className="mb-3">{t("admin.highlights")}</h2>
            <p>{t("admin.highlightsNote")}</p>
          </section>

          <section className="glass-panel p-6 sm:p-8">
            <h2>{t("admin.tiles")}</h2>
            <p className="mt-1 mb-3 text-zinc-500 dark:text-zinc-400">
              {t.rich("admin.tilesNote", {
                link: (text) => (
                  <Link href="/admin/spaces" className="font-semibold text-ink underline underline-offset-4 dark:text-paper">
                    {text}
                  </Link>
                ),
              })}
            </p>
            <ul>
              {tiles.map((tile) => (
                <li key={tile.id} className={ROW}>
                  <p className="font-semibold">{tile.title_override || tile.space.title}</p>
                  <div className="flex flex-wrap gap-2">
                    <select
                      aria-label={t("admin.tileSize", { title: tile.space.title })}
                      value={`${tile.col_span}x${tile.row_span}`}
                      onChange={(e) => resize(tile, e.target.value)}
                      className="glass-input w-auto py-2"
                    >
                      {(["1x1", "2x1", "1x2", "2x2"] as const).map((size) => (
                        <option key={size} value={size}>
                          {t(`admin.size${size}`)}
                        </option>
                      ))}
                    </select>
                    <button type="button" className="btn-quiet" onClick={() => ask(t("admin.removeTile"), () => send("DELETE", `/admin/landing-tiles/${tile.id}`))}>
                      {t("admin.removeTile")}
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          </section>
        </>
      )}
    </div>
  );
}
