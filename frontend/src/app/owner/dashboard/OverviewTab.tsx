import Link from "next/link";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { Analytics } from "@/lib/types";
import { Stats, TABLE } from "./Stats";

export function OverviewTab({ data }: { data: Analytics }) {
  const t = useTranslations("owner");
  const f = useFormat();
  return (
    <div className="grid gap-5">
      <Stats
        items={[
          { label: t("totalViews"), value: f.number(data.total_views) },
          { label: t("totalBookings"), value: f.number(data.total_bookings), note: t("totalBookingsNote") },
          { label: t("activeBookings"), value: f.number(data.active_bookings), note: t("activeBookingsNote") },
          { label: t("pendingCancellations"), value: f.number(data.pending_cancellations) },
        ]}
      />
      {data.spaces.length === 0 ? (
        <div className="glass-panel grid justify-items-start gap-4 p-6">
          <p>{t("noSpaces")}</p>
          <Link href="/owner/spaces/new" className="btn">
            {t("registerSpace")}
          </Link>
        </div>
      ) : (
        <div className="glass-panel overflow-x-auto p-3" tabIndex={0} role="region" aria-label={t("trafficTable")}>
          <table className={TABLE}>
            <thead>
              <tr>
                <th scope="col">{t("space")}</th>
                {[t("views"), t("bookings"), t("active"), t("pendingCancellations")].map((h) => (
                  <th key={h} scope="col" className="text-end">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {data.spaces.map((s) => (
                <tr key={s.space_id}>
                  <td className="min-w-40 font-semibold">
                    <Link href={`/spaces/${s.slug}`} className="underline-offset-4 hover:underline">
                      {s.title}
                    </Link>
                  </td>
                  {[s.views, s.total_bookings, s.active_bookings, s.pending_cancellations].map((n, i) => (
                    <td key={i} className="text-end tabular-nums">
                      {f.number(n)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
