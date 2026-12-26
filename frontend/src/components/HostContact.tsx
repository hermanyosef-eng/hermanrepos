import { Mail, MessageCircle, Phone } from "lucide-react";
import { useTranslations } from "next-intl";
import { whatsappLink } from "@/lib/phone";
import type { MyBooking } from "@/lib/types";

const LINK = "btn-quiet relative z-10 min-h-11 max-w-full gap-2";

/** Kontak resmi host untuk booking yang sudah dibayar. Backend yang menentukan kapan isinya dikirim. */
export function HostContact({ contact }: { contact: NonNullable<MyBooking["host_contact"]> }) {
  const t = useTranslations("bookings");
  const { phone, email } = contact;
  const whatsapp = phone && whatsappLink(phone);
  const icon = { className: "size-5 shrink-0", strokeWidth: 1.5, "aria-hidden": true };
  return (
    <div role="group" aria-label={t("hostContact")} className="flex flex-wrap items-center gap-2 border-t border-zinc-900/10 pt-4 dark:border-white/10">
      <p className="basis-full text-sm text-zinc-500 dark:text-zinc-400" aria-hidden>
        {t("hostContact")}
      </p>
      {phone && (
        <a href={`tel:${phone}`} aria-label={`${t("contactPhone")}: ${phone}`} className={LINK}>
          <Phone {...icon} />
          <bdi dir="ltr">{phone}</bdi>
        </a>
      )}
      {whatsapp && (
        <a href={whatsapp} target="_blank" rel="noopener noreferrer" className={LINK}>
          <MessageCircle {...icon} />
          {t("contactWhatsapp")}
        </a>
      )}
      {email && (
        <a href={`mailto:${email}`} aria-label={`${t("contactEmail")}: ${email}`} className={LINK}>
          <Mail {...icon} />
          <bdi dir="ltr" className="min-w-0 wrap-anywhere">
            {email}
          </bdi>
        </a>
      )}
    </div>
  );
}
