"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api, apiPage, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { isAdmin } from "@/lib/roles";
import { useSession } from "@/lib/useSession";
import { TABLE } from "@/app/owner/dashboard/Stats";
import { FormError } from "./FormError";
import { Pager } from "./Pager";

/** Sama dengan historyPageSize di backend. */
const SIZE = 20;

interface Change {
  id: number;
  entity: string;
  action: "insert" | "update" | "delete";
  actor_id: string;
  actor_role: string;
  /** [sebelum, sesudah], atau null untuk nilai rahasia. */
  changes: Record<string, [unknown, unknown] | null>;
  created_at: string;
}

type Source = "account" | "booking" | "space";

/** Riwayat perubahan dari ketiga service, satu sumber per tab. Admin melihat semua, user lain hanya miliknya. */
export function HistoryView() {
  const t = useTranslations("history");
  const f = useFormat();
  const user = useSession()?.user;
  const admin = isAdmin(user?.role);
  const sources: Source[] = admin || user?.is_spaceowner ? ["account", "booking", "space"] : ["account", "booking"];
  const [view, setView] = useState<{ source: Source; page: number }>({ source: "account", page: 1 });
  const [data, setData] = useState<{ items: Change[]; total: number; names: Record<string, string> } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    let stale = false;
    setData(null);
    setError(null);
    (async () => {
      const found = await apiPage<Change>(`/history/${view.source}?page=${view.page}`);
      const ids = [...new Set(found.items.map((c) => c.actor_id).filter(Boolean))];
      // Nama hanya untuk admin; tanpa nama pun riwayatnya tetap terbaca.
      const names = admin && ids.length ? await api<Record<string, string>>(`/history/account/actors?ids=${ids.join(",")}`).catch(() => ({})) : {};
      if (!stale) setData({ ...found, names });
    })().catch((err: unknown) => {
      if (!stale) setError(toApiError(err));
    });
    return () => {
      stale = true;
    };
  }, [view, admin]);

  const label = (group: "entity" | "field" | "action" | "role", key: string) => {
    // Kuncinya datang dari database, jadi bisa saja belum punya terjemahan.
    const name = `${group}.${key}` as "entity.users";
    return t.has(name) ? t(name) : key;
  };
  const who = (c: Change) => {
    if (!c.actor_id) return t("system");
    if (c.actor_id === user?.id) return t("you");
    const role = label("role", c.actor_role);
    return data?.names[c.actor_id] ? `${data.names[c.actor_id]} (${role})` : role;
  };
  const value = (v: unknown) => {
    if (v === null || v === undefined || v === "") return "—";
    if (typeof v === "boolean") return t(v ? "yes" : "no");
    if (typeof v === "string" && /^\d{4}-\d\d-\d\dT/.test(v)) return f.dateTime(v);
    return typeof v === "object" ? JSON.stringify(v) : String(v);
  };

  return (
    <section className="mx-auto grid w-full max-w-6xl gap-5" aria-labelledby="history-title">
      <div>
        <h1 id="history-title">{t("title")}</h1>
        <p className="mt-1">{t(admin ? "noteAdmin" : "note")}</p>
      </div>
      <div className="flex flex-wrap gap-2" role="group" aria-label={t("source")}>
        {sources.map((s) => (
          <button key={s} type="button" aria-pressed={s === view.source} className={s === view.source ? "btn min-h-11" : "btn-quiet min-h-11"} onClick={() => setView({ source: s, page: 1 })}>
            {t(`tab.${s}`)}
          </button>
        ))}
      </div>
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && data.items.length === 0 && <p>{t("empty")}</p>}
      {data && data.items.length > 0 && (
        <div className="glass-panel overflow-x-auto p-2">
          <table className={TABLE}>
            <thead>
              <tr>
                <th className="text-start">{t("when")}</th>
                <th className="text-start">{t("who")}</th>
                <th className="text-start">{t("what")}</th>
                <th className="text-start">{t("changes")}</th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((c) => (
                <tr key={c.id} className="align-top">
                  <td className="whitespace-nowrap">{f.dateTime(c.created_at)}</td>
                  <td>
                    <bdi>{who(c)}</bdi>
                  </td>
                  <td>
                    {label("entity", c.entity)} · {label("action", c.action)}
                  </td>
                  <td>
                    <ul className="grid gap-1">
                      {Object.entries(c.changes).map(([field, pair]) => (
                        <li key={field} className="break-words">
                          <span className="font-semibold">{label("field", field)}: </span>
                          {pair ? (
                            <bdi>
                              {c.action === "insert" ? value(pair[1]) : c.action === "delete" ? value(pair[0]) : `${value(pair[0])} → ${value(pair[1])}`}
                            </bdi>
                          ) : (
                            t("hidden")
                          )}
                        </li>
                      ))}
                    </ul>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {data && <Pager page={view.page} total={data.total} size={SIZE} onPage={(page) => setView({ ...view, page })} />}
    </section>
  );
}
