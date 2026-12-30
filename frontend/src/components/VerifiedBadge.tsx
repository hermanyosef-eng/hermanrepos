import { BadgeCheck } from "lucide-react";
import { useTranslations } from "next-intl";

/** Centang hijau untuk akun yang identitasnya sudah terverifikasi. */
export function VerifiedBadge() {
  const t = useTranslations("onboarding");
  return (
    <span className="badge-success inline-flex items-center gap-1.5">
      <BadgeCheck className="size-4" strokeWidth={2} aria-hidden />
      {t("statusVERIFIED")}
    </span>
  );
}
