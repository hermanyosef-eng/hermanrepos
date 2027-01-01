import Link from "next/link";
import { useTranslations } from "next-intl";

/** Sub-tab Jelajah: space atau talent. Dipakai di /explore dan /talent, jadi tab bawah ponsel tidak bertambah. */
export function TalentTabs({ current }: { current: "spaces" | "talent" | "experiences" }) {
  const t = useTranslations("talent");
  return (
    <nav aria-label={t("tabsLabel")} className="flex gap-2">
      {([["spaces", "/explore"], ["talent", "/talent"], ["experiences", "/experiences"]] as const).map(([key, href]) => (
        <Link key={key} href={href} aria-current={current === key ? "page" : undefined} className={`${current === key ? "btn" : "btn-quiet"} min-h-11`}>
          {t(`tab-${key}`)}
        </Link>
      ))}
    </nav>
  );
}
