"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Toggle } from "@/components/Toggle";
import { VoucherCard, VoucherManager } from "@/components/VoucherManager";
import { api } from "@/lib/api";
import type { Space, Voucher } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";

const PLATFORM = "/owner/vouchers/platform";

export function OwnerVouchers() {
  const t = useTranslations("vouchers");
  const [data, setData] = useState<{ spaces: Space[]; platform: Voucher[] } | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    const [spaces, platform] = await Promise.all([api<Space[]>("/provider/spaces"), api<Voucher[]>(PLATFORM)]);
    setData({ spaces, platform });
  }, []);
  const { error, send } = useAdminActions(load);

  async function toggle(v: Voucher) {
    setBusy(true);
    await send(v.activated ? "DELETE" : "PUT", `${PLATFORM}/${v.id}`);
    setBusy(false);
  }

  return (
    <div className="grid grid-cols-1 gap-10">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && (
        <>
          <section className="grid grid-cols-1 gap-5">
            <div>
              <h2>{t("mineTitle")}</h2>
              <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("ownerNote")}</p>
            </div>
            <VoucherManager path="/owner/vouchers" spaces={data.spaces} />
          </section>
          <section className="grid grid-cols-1 gap-5">
            <div>
              <h2>{t("platformTitle")}</h2>
              <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("platformNote")}</p>
            </div>
            {data.platform.length === 0 ? (
              <p className="glass-panel p-6 sm:p-8">{t("noPlatform")}</p>
            ) : (
              <ul className="grid gap-4 xl:grid-cols-2">
                {data.platform.map((v) => (
                  <VoucherCard
                    key={v.id}
                    voucher={v}
                    scope="platform"
                    action={<Toggle label={t("usePlatform", { code: v.code })} on={v.activated} disabled={busy} onClick={() => void toggle(v)} />}
                  />
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  );
}
