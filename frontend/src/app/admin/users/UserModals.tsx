"use client";

import type { FormEvent, ReactNode } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, getSession, setSession } from "@/lib/api";
import { canOwnSpaces, isAdmin, isSuperadmin } from "@/lib/roles";
import type { UserView } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

interface Props {
  user: UserView;
  onClose: () => void;
  onSaved: (message: string) => void;
}

const strong = (text: ReactNode) => <span className="font-semibold wrap-anywhere">{text}</span>;

export function EditUserModal({ user, isSelf, onClose, onSaved }: Props & { isSelf: boolean }) {
  const t = useTranslations();
  // Superadmin adalah jalan masuk darurat, jadi username-nya permanen setelah terisi.
  const fixed = user.role === "superadmin" && !!user.username;
  const { error, busy, run } = useSubmit(onSaved);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      const saved = await api<UserView>(`/admin/users/${user.id}`, { method: "PATCH", body });
      const s = getSession();
      if (isSelf && s) setSession({ ...s, user: { ...s.user, full_name: saved.name, username: saved.username, email: saved.email } });
      return saved.email === user.email
        ? t("users.saved", { name: saved.name })
        : t("users.savedEmail", { name: saved.name });
    });
  }

  return (
    <Modal title={t("users.editTitle")} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
        <label className="field">
          {t("profile.legalName")}
          <input name="name" defaultValue={user.name} required minLength={2} maxLength={100} className="glass-input" />
        </label>
        <label className="field">
          {t("common.username")}
          <input
            name="username"
            defaultValue={user.username ?? ""}
            minLength={3}
            maxLength={30}
            pattern="[A-Za-z0-9][A-Za-z0-9_.]*"
            title={t("common.usernameHint")}
            autoCapitalize="none"
            readOnly={fixed}
            className="glass-input read-only:opacity-60"
          />
          {fixed && <span className="field-hint">{t("users.usernameFixed")}</span>}
        </label>
        <label className="field sm:col-span-2">
          {t("common.email")}
          <input name="email" type="email" defaultValue={user.email} required className="glass-input" />
        </label>
        <label className="field">
          {t("common.location")}
          <input name="location" defaultValue={user.location ?? ""} maxLength={120} className="glass-input" />
        </label>
        <label className="field">
          {t("common.phone")}
          <input name="phone" type="tel" defaultValue={user.phone ?? ""} maxLength={20} className="glass-input" />
        </label>
        <label className="field sm:col-span-2">
          {t("common.role")}
          {/* Select yang disabled tidak ikut terkirim, jadi role akun sendiri dan superadmin tidak berubah. */}
          <select name="role" defaultValue={!isAdmin(user.role) && user.is_spaceowner ? "spaceowner" : user.role} disabled={isSelf || isSuperadmin(user.role)} className="glass-input disabled:opacity-60">
            <option value="customer">{t("roles.customer")}</option>
            <option value="spaceowner">{t("roles.spaceowner")}</option>
            {/* Admin baru hanya lewat undangan, jadi role admin cuma muncul untuk yang sudah admin. */}
            {isAdmin(user.role) && <option value={user.role}>{t(`roles.${user.role}`)}</option>}
          </select>
          <span className="field-hint">
            {isSelf ? t("users.roleSelf") : isSuperadmin(user.role) ? t("users.roleFixed") : t("users.roleOther")}
          </span>
        </label>
        <div className="grid gap-4 sm:col-span-2">
          <FormError error={error} />
          <div className="flex flex-wrap gap-3">
            <button className="btn" disabled={busy}>
              {t("common.save")}
            </button>
            <button type="button" className="btn-quiet px-6" onClick={onClose}>
              {t("common.cancel")}
            </button>
          </div>
        </div>
      </form>
    </Modal>
  );
}

export function StatusModal({ user, onClose, onSaved }: Props) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onSaved);
  const next = !user.is_active;
  return (
    <Modal title={t(next ? "users.activateTitle" : "users.deactivateTitle", { name: user.name })} onClose={onClose}>
      {next ? (
        <>
          <p>{t.rich("users.activateNote", { email: user.email, b: strong })}</p>
          {canOwnSpaces(user) && <p>{t("users.activateOwnerNote")}</p>}
        </>
      ) : (
        <>
          <p>{t.rich("users.deactivateNote", { email: user.email, b: strong })}</p>
          {canOwnSpaces(user) && (
            <p>{t("users.deactivateOwnerNote")}</p>
          )}
        </>
      )}
      <FormError error={error} />
      <div className="flex flex-wrap gap-3">
        <button type="button" autoFocus className="btn-quiet px-6" onClick={onClose}>
          {t("common.cancel")}
        </button>
        <button
          type="button"
          disabled={busy}
          className={next ? "btn" : "btn-danger"}
          onClick={() =>
            void run(async () => {
              await api(`/admin/users/${user.id}/status`, { method: "PATCH", body: { is_active: next } });
              return t(next ? "users.activated" : "users.deactivated", { name: user.name });
            })
          }
        >
          {next ? t("users.activate") : t("users.deactivate")}
        </button>
      </div>
    </Modal>
  );
}
