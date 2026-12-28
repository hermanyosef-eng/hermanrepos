"use client";

import { Search } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import { Avatar } from "@/components/Avatar";
import { FormError } from "@/components/FormError";
import { Success } from "@/components/Success";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { canManage, isSuperadmin, ROLES } from "@/lib/roles";
import type { Role, UserView } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";
import { EditUserModal, StatusModal } from "./UserModals";

/** Hanya status yang perlu diperhatikan yang memakai badge. */
function Status({ active }: { active: boolean }) {
  const t = useTranslations("users");
  return active ? <>{t("active")}</> : <span className="badge-danger">{t("inactive")}</span>;
}

export function UserList() {
  const t = useTranslations();
  const f = useFormat();
  const session = useAdminSession();
  const signedIn = !!session;
  const [search, setSearch] = useState("");
  const [role, setRole] = useState<Role | "">("");
  const [users, setUsers] = useState<UserView[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [modal, setModal] = useState<{ kind: "edit" | "status"; user: UserView } | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [version, setVersion] = useState(0);

  useEffect(() => {
    if (!signedIn) return;
    const ctrl = new AbortController();
    // Tunggu ketikan berhenti sebentar supaya tidak ada request di setiap huruf.
    const timer = setTimeout(async () => {
      try {
        const query = new URLSearchParams({ search, role });
        setUsers(await api<UserView[]>(`/admin/users?${query}`, { signal: ctrl.signal }));
        setError(null);
      } catch (err) {
        if (ctrl.signal.aborted) return;
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      }
    }, 250);
    return () => {
      clearTimeout(timer);
      ctrl.abort();
    };
  }, [signedIn, search, role, version]);

  function saved(message: string) {
    setModal(null);
    setDone(message);
    setVersion((v) => v + 1);
  }

  function open(kind: "edit" | "status", user: UserView) {
    setDone(null);
    setModal({ kind, user });
  }

  if (!session) return null;
  const me = session.user.id;
  // Customer yang mengaktifkan mode space owner punya dua peran.
  const roleText = (u: UserView) => t(`roles.${u.role}`) + (u.role === "customer" && u.is_spaceowner ? ` + ${t("roles.spaceowner")}` : "");
  const actions = (u: UserView) => (
    <div className="flex gap-2">
      {canManage(session.user, u) ? (
        <button type="button" className="btn-quiet px-3 py-1.5 text-sm" aria-label={t("common.editItem", { name: u.name })} onClick={() => open("edit", u)}>
          {t("common.edit")}
        </button>
      ) : (
        <span className="px-2 py-1.5 text-sm">{t("users.superadminOnly")}</span>
      )}
      {u.id === me && <span className="self-center px-2 text-sm whitespace-nowrap">{t("users.you")}</span>}
      {u.id !== me && canManage(session.user, u) && !(isSuperadmin(u.role) && u.is_active) && (
        <button
          type="button"
          className={`btn-quiet px-3 py-1.5 text-sm ${u.is_active ? "text-danger dark:text-danger-soft" : ""}`}
          aria-label={t(u.is_active ? "users.deactivateName" : "users.activateName", { name: u.name })}
          onClick={() => open("status", u)}
        >
          {u.is_active ? t("users.deactivate") : t("users.activate")}
        </button>
      )}
    </div>
  );
  return (
    <div className="@container grid gap-4">
      <label className="glass-pill flex items-center gap-3 px-6 has-focus-visible:outline-2 has-focus-visible:outline-brand">
        <Search strokeWidth={1.5} className="size-5 shrink-0" aria-hidden />
        <span className="sr-only">{t("users.search")}</span>
        <input
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder={t("users.searchPlaceholder")}
          className="w-full bg-transparent py-4 outline-none placeholder:text-zinc-500 dark:placeholder:text-zinc-400"
        />
      </label>

      <div role="group" aria-label={t("users.filterRole")} className="flex flex-wrap items-center gap-2">
        {(["", ...ROLES] as const).map((value) => (
          <button
            key={value}
            type="button"
            aria-pressed={role === value}
            onClick={() => setRole(value)}
            className="glass-pill px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
          >
            {value ? t(`roles.${value}`) : t("common.all")}
          </button>
        ))}
        <p role="status" className="ms-auto px-2">
          {users ? t("users.count", { count: users.length }) : !error && t("users.loading")}
        </p>
      </div>

      <FormError error={error} />
      <Success>{done}</Success>

      {users?.length === 0 && <p className="glass-panel p-6">{t("users.empty")}</p>}

      {users && users.length > 0 && (
        <>
          <div className="glass-panel hidden overflow-x-auto p-3 @min-[68rem]:block">
            <table className="w-full text-start text-sm">
              <thead>
                <tr>
                  {[t("common.name"), t("common.username"), t("common.email"), t("common.location"), t("common.phone"), t("common.role"), t("common.status"), t("users.joined"), t("users.actions")].map((h) => (
                    <th key={h} scope="col" className="px-2 py-3 font-semibold whitespace-nowrap">
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {users.map((u) => (
                  <tr key={u.id} className="border-t border-zinc-900/10 dark:border-white/10">
                    <td className="px-2 py-3 font-semibold wrap-anywhere">
                      <span className="flex items-center gap-3">
                        <Avatar name={u.name} url={u.avatar_url} />
                        <span>
                          {u.name}
                          {u.owner_display_name && <span className="block font-normal text-zinc-600 dark:text-zinc-300">{u.owner_display_name}</span>}
                        </span>
                      </span>
                    </td>
                    <td className="px-2 py-4">{u.username ?? "-"}</td>
                    <td className="px-2 py-4">
                      {/* Email panjang turun baris di "@", bukan di tengah kata. */}
                      {u.email.split("@")[0]}
                      <wbr />@{u.email.split("@")[1]}
                    </td>
                    <td className="px-2 py-4 wrap-anywhere">{u.location ?? "-"}</td>
                    <td className="px-2 py-4 whitespace-nowrap">{u.phone ?? "-"}</td>
                    <td className="px-2 py-4">{roleText(u)}</td>
                    <td className="px-2 py-4">
                      <Status active={u.is_active} />
                    </td>
                    <td className="px-2 py-4 whitespace-nowrap">{f.mediumDate(u.created_at)}</td>
                    <td className="px-2 py-3">{actions(u)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <ul className="grid gap-3 @min-[44rem]:grid-cols-2 @min-[68rem]:hidden">
            {users.map((u) => (
              <li key={u.id} className="glass-panel p-5">
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <Avatar name={u.name} url={u.avatar_url} size="md" />
                    <h2 className="wrap-anywhere">{u.name}</h2>
                  </div>
                  {!u.is_active && <Status active={false} />}
                </div>
                <dl className="mt-3 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
                  {[
                    [t("common.role"), roleText(u)],
                    [t("profile.ownerAlias"), u.owner_display_name],
                    [t("common.username"), u.username],
                    [t("common.email"), u.email],
                    [t("common.location"), u.location],
                    [t("common.phone"), u.phone],
                    [t("users.joined"), f.mediumDate(u.created_at)],
                  ].map(([k, v]) => (
                    <div key={k} className="contents">
                      <dt className="text-zinc-500 dark:text-zinc-400">{k}</dt>
                      <dd className="wrap-anywhere">{v ?? "-"}</dd>
                    </div>
                  ))}
                </dl>
                <div className="mt-4">{actions(u)}</div>
              </li>
            ))}
          </ul>
        </>
      )}

      {modal?.kind === "edit" && (
        <EditUserModal user={modal.user} isSelf={modal.user.id === me} onClose={() => setModal(null)} onSaved={saved} />
      )}
      {modal?.kind === "status" && <StatusModal user={modal.user} onClose={() => setModal(null)} onSaved={saved} />}
    </div>
  );
}
