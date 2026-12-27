"use client";

import { useTranslations } from "next-intl";
import { VoucherManager } from "@/components/VoucherManager";
import { isSuperadmin } from "@/lib/roles";
import { useAdminSession } from "@/lib/useAdminSession";
import { CommissionTiers } from "./CommissionTiers";

export function VouchersAdmin() {
  const t = useTranslations("vouchers");
  const session = useAdminSession();
  if (!session) return null;
  return (
    <div className="grid grid-cols-1 gap-10">
      <section className="grid grid-cols-1 gap-5">
        <div>
          <h2>{t("platformTitle")}</h2>
          <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("adminNote")}</p>
        </div>
        <VoucherManager path="/admin/vouchers" />
      </section>
      <CommissionTiers editable={isSuperadmin(session.user.role)} />
    </div>
  );
}
