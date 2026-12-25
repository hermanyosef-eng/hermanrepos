"use client";

import Link from "next/link";
import { useCallback, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import type { Highlight, LandingTile } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { ROW } from "../row";

export function LandingAdmin() {
  const session = useAdminSession();
  return session && <Content token={session.access_token} />;
}

function Content({ token }: { token: string }) {
  const t = useTranslations();
  const [data, setData] = useState<{ tiles: LandingTile[]; highlights: Highlight[] } | null>(null);
  const load = useCallback(async () => {
    const [tiles, highlights] = await Promise.all([
      api<LandingTile[]>("/admin/landing-tiles", { token }),
      api<Highlight[]>("/admin/highlights", { token }),
    ]);
    setData({ tiles, highlights });
  }, [token]);
  const { error, send } = useAdminActions(token, load);

  function resize(resized: LandingTile, size: string) {
    const [col_span, row_span] = size.split("x").map(Number);
    const { space: _space, ...tile } = resized;
    void send("PUT", "/admin/landing-tiles", { ...tile, col_span, row_span });
  }

  async function addHighlight(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const fields = Object.fromEntries(new FormData(form));
    if (await send("POST", "/admin/highlights", { ...fields, is_published: true })) form.reset();
  }

  return (
    <div className="grid gap-5">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("admin.loading")}</p>}
      {data && (
        <>
          <section className="glass-panel p-6 sm:p-8">
            <h2 className="mb-3">{t("admin.highlights")}</h2>
            <ul>
              {data.highlights.map((h) => (
                <li key={h.id} className={ROW}>
                  <p className="font-semibold">
                    {h.title} {!h.is_published && t("admin.draft")}
                  </p>
                  <button type="button" className="btn-quiet" onClick={() => void send("PUT", `/admin/highlights/${h.id}`, { ...h, is_published: !h.is_published })}>
                    {h.is_published ? t("admin.toDraft") : t("admin.publish")}
                  </button>
                </li>
              ))}
            </ul>
            <form onSubmit={addHighlight} className="mt-4 grid max-w-xl gap-3">
              <label className="field">
                {t("common.title")}
                <input name="title" required className="glass-input" />
              </label>
              <label className="field">
                {t("admin.content")}
                <textarea name="content" required rows={3} className="glass-input" />
              </label>
              <button className="btn justify-self-start">{t("admin.publishHighlight")}</button>
            </form>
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
              {data.tiles.map((tile) => (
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
                    <button type="button" className="btn-quiet" onClick={() => void send("DELETE", `/admin/landing-tiles/${tile.id}`)}>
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
