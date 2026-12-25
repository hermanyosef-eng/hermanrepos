"use client";

import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { PasswordForm } from "@/components/PasswordForm";
import { useAdminSession } from "@/lib/useAdminSession";

export function ForcePasswordChange() {
  const t = useTranslations();
  const router = useRouter();
  const session = useAdminSession();
  return (
    session && (
      <div className="mx-auto mt-6 max-w-xl">
        <PasswordForm
          token={session.access_token}
          onChanged={() => router.replace("/admin")}
          heading={
            <>
              <h1>{t("meta.forcePassword")}</h1>
              <p className="mt-2 text-pretty">{t("admin.passwordNote")}</p>
            </>
          }
        />
      </div>
    )
  );
}
