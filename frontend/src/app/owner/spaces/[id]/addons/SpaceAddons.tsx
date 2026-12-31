"use client";

import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { AddonImage } from "@/components/AddonImage";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Addon, AddonLink, Space } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useOwner } from "../../../OwnerShell";

/** Item katalog mana yang tersedia di space ini, beserta harga dan stoknya di sana. */
export function SpaceAddons({ id }: { id: string }) {
  const t = useTranslations("addons");
  const f = useFormat();
  const { toast } = useOwner();
  const [data, setData] = useState<{ space: Space | undefined; items: Addon[] } | null>(null);
  const [links, setLinks] = useState<Record<string, AddonLink>>({});
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    const [spaces, items, linked] = await Promise.all([
      api<Space[]>("/provider/spaces"),
      api<Addon[]>("/provider/addons"),
      api<AddonLink[]>(`/provider/spaces/${id}/addons`),
    ]);
    const space = spaces.find((s) => s.id === id);
    setData({ space, items: items.filter((a) => a.currency === space?.currency) });
    setLinks(Object.fromEntries(linked.map((l) => [l.addon_id, l])));
  }, [id]);
  const { error, send } = useAdminActions(load);

  const number = (v: string) => (v === "" ? null : Math.max(0, Math.floor(Number(v))));
  const change = (link: AddonLink) => setLinks((all) => ({ ...all, [link.addon_id]: link }));

  async function save() {
    if (!data) return;
    setBusy(true);
    const items = data.items.flatMap((a) => links[a.id] ?? []);
    if (await send("PUT", `/provider/spaces/${id}/addons`, { items })) toast(t("saved"));
    setBusy(false);
  }

  return (
    <div className="grid gap-5">
      <p className="max-w-prose text-zinc-600 dark:text-zinc-300">
        {data?.space && <strong dir="auto">{data.space.title}. </strong>}
        {t("spaceHint")}
      </p>
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && data.items.length === 0 && (
        <p className="glass-panel grid justify-items-start gap-3 p-6">
          {t("noCatalog")}
          <Link href="/owner/addons" className="btn">
            {t("openCatalog")}
          </Link>
        </p>
      )}
      {data && data.items.length > 0 && (
        <>
          <ul className="grid gap-3">
            {data.items.map((a) => {
              const link = links[a.id];
              return (
                <li key={a.id} className="glass-panel grid gap-3 p-4 sm:grid-cols-[1fr_12rem_8rem] sm:items-end">
                  <label className="flex items-start gap-3">
                    <input
                      type="checkbox"
                      className="mt-1 size-5"
                      checked={!!link}
                      onChange={(e) =>
                        setLinks((all) => {
                          const next = { ...all };
                          if (e.target.checked) next[a.id] = { addon_id: a.id, override_price: null, stock_qty: null };
                          else delete next[a.id];
                          return next;
                        })
                      }
                    />
                    <AddonImage url={a.image_url} category={a.category} className="size-14" />
                    <span className="wrap-anywhere">
                      <strong dir="auto">{a.name}</strong>
                      <span className="block text-sm">
                        <bdi>{f.money(a.base_price, a.currency)}</bdi> {t(`unit-${a.pricing_unit}`)}
                      </span>
                      {a.pay_at_venue && <span className="block text-sm font-semibold">{t("venue")}</span>}
                    </span>
                  </label>
                  {link && (
                    <>
                      <label className="field">
                        {t("spacePrice")}
                        <input type="number" min={0} className="glass-input min-w-0" placeholder={t("samePrice")} value={link.override_price ?? ""} onChange={(e) => change({ ...link, override_price: number(e.target.value) })} />
                      </label>
                      {!a.pay_at_venue && (
                        <label className="field">
                          {t("stock")}
                          <input type="number" min={0} className="glass-input min-w-0" placeholder={t("unlimited")} value={link.stock_qty ?? ""} onChange={(e) => change({ ...link, stock_qty: number(e.target.value) })} />
                        </label>
                      )}
                    </>
                  )}
                </li>
              );
            })}
          </ul>
          <button type="button" className="btn w-fit" disabled={busy} onClick={() => void save()}>
            {t("save")}
          </button>
        </>
      )}
    </div>
  );
}
