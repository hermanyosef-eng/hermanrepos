"use client";

import { useRef, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Success } from "@/components/Success";
import { api } from "@/lib/api";
import { canInviteAdmin } from "@/lib/roles";
import { useAdminSession } from "@/lib/useAdminSession";
import { useSubmit } from "@/lib/useSubmit";

export function InviteAdmin() {
  const session = useAdminSession();
  return session && canInviteAdmin(session.user.role) ? <InviteAdminForm token={session.access_token} /> : null;
}

function InviteAdminForm({ token }: { token: string }) {
  const t = useTranslations();
  const form = useRef<HTMLFormElement>(null);
  const [done, setDone] = useState<string | null>(null);
  const { error, busy, run } = useSubmit((message) => {
    setDone(message);
    form.current?.reset();
  });

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const email = String(new FormData(e.currentTarget).get("email"));
    setDone(null);
    void run(async () => {
      await api("/admin/invitations", { method: "POST", token, body: { email } });
      return t("users.invited", { email });
    });
  }

  return (
    <form ref={form} onSubmit={submit} className="glass-panel grid max-w-xl gap-4 p-6 sm:p-8">
      <p>{t("users.inviteNote")}</p>
      <label className="field">
        {t("common.email")}
        <input name="email" type="email" required className="glass-input" />
      </label>
      <FormError error={error} />
      <Success>{done}</Success>
      <button className="btn justify-self-start" disabled={busy}>
        {t("users.sendInvite")}
      </button>
    </form>
  );
}
