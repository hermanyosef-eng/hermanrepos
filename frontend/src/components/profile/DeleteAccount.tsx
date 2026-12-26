"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, setSession } from "@/lib/api";
import { DELETE_ACCOUNT_ID } from "@/lib/deleteAccount";
import { announceUnread } from "@/lib/unread";
import { useSubmit } from "@/lib/useSubmit";

/** Penghapusan akun oleh pemiliknya sendiri. */
export function DeleteAccount({ hasPassword }: { hasPassword: boolean }) {
  const t = useTranslations("deletion");
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLElement>(null);
  // Bagian ini baru ada setelah profil dimuat, jadi browser tidak menggulir ke sini sendiri.
  useEffect(() => {
    if (window.location.hash === `#${DELETE_ACCOUNT_ID}`) ref.current?.scrollIntoView();
  }, []);
  return (
    <section ref={ref} id={DELETE_ACCOUNT_ID} aria-labelledby="delete-title" className="glass-panel grid scroll-mt-28 gap-4 border-rose-500/40 p-6 sm:p-8 dark:border-rose-400/40">
      <div>
        <h2 id="delete-title">{t("title")}</h2>
        <p className="mt-1">{t("summary")}</p>
      </div>
      <button type="button" className="btn-danger justify-self-start" onClick={() => setOpen(true)}>
        {t("open")}
      </button>
      {open && <Confirm hasPassword={hasPassword} onClose={() => setOpen(false)} />}
    </section>
  );
}

function Confirm({ hasPassword, onClose }: { hasPassword: boolean; onClose: () => void }) {
  const t = useTranslations("deletion");
  const common = useTranslations("common");
  const word = useLocale() === "id" ? "HAPUS" : "DELETE";
  const [typed, setTyped] = useState("");
  const { error, busy, run } = useSubmit(() => undefined);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const current_password = String(new FormData(e.currentTarget).get("current_password") ?? "");
    void run(async () => {
      await api("/profile/delete-account", { method: "POST", body: { current_password, confirm: typed.trim() } });
      // Sesi dan cookie sudah dicabut backend; muat ulang dari awal supaya tidak ada data akun yang tersisa di halaman.
      setSession(null);
      announceUnread(0);
      window.location.assign("/");
      return "";
    });
  }

  return (
    <Modal title={t("modalTitle")} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <ul className="grid list-disc gap-2 ps-5">
          <li>{t("erased")}</li>
          <li>{t("kept")}</li>
          <li>{t("balance")}</li>
          <li>{t("blockers")}</li>
        </ul>
        <p className="font-semibold">{t("final")}</p>
        {hasPassword ? (
          <label className="field">
            {t("password")}
            <input name="current_password" type="password" required maxLength={72} autoComplete="current-password" className="glass-input" />
          </label>
        ) : (
          <p>{t("recentLogin")}</p>
        )}
        <label className="field">
          {t("typeWord", { word })}
          <input value={typed} onChange={(e) => setTyped(e.target.value)} required autoComplete="off" autoCapitalize="characters" dir="ltr" className="glass-input rtl:text-end" />
        </label>
        <FormError error={error} />
        <div className="flex flex-wrap gap-3">
          <button className="btn-danger" disabled={busy || typed.trim() !== word}>
            {t("submit")}
          </button>
          <button type="button" className="btn-quiet px-6" onClick={onClose}>
            {common("cancel")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
