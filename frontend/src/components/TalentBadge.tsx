import { BadgeCheck } from "lucide-react";
import { useTranslations } from "next-intl";

/** Badge talent terverifikasi di sebelah nama. Dibeli per tahun, bukan tanda KYC. */
export function TalentBadge({ className = "size-5" }: { className?: string }) {
  const t = useTranslations("talent");
  return (
    <span title={t("verified")} className="inline-flex shrink-0 align-middle">
      <BadgeCheck className={`${className} fill-sky-500 text-white dark:text-zinc-900`} strokeWidth={2} aria-hidden />
      <span className="sr-only">{t("verified")}</span>
    </span>
  );
}
