import { useTranslations } from "next-intl";
import { useFormat } from "./format";
import type { VoucherRules } from "./types";

/** Syarat jadwal, durasi, dan room sebagai kalimat, sama di halaman promo dan di daftar voucher pemiliknya. */
export function useVoucherRequirements() {
  const t = useTranslations("vouchers");
  const f = useFormat();
  const days = (list: number[]) => (list.length ? list.map((d) => f.dayName(d)).join(", ") : t("everyDay"));
  return (v: VoucherRules, roomNames: string[] = []): string[] =>
    [
      ...v.windows.map((w) => t("reqWindow", { days: days(w.days), from: f.clockText(w.from), to: f.clockText(w.to === "00:00" ? "24:00" : w.to) })),
      v.min_hours > 0 && t("reqMinHours", { count: v.min_hours }),
      roomNames.length > 0 && t("reqRooms", { rooms: roomNames.join(", ") }),
    ].filter((x): x is string => !!x);
}
