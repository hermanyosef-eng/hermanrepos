import { Mail, MessageCircle, Phone } from "lucide-react";
import { useTranslations } from "next-intl";
import { whatsappLink } from "@/lib/phone";
import type { Space } from "@/lib/types";

const LINK = "btn-quiet max-w-full gap-2";

/** Kontak resmi brand dan lokasi di kartu host. Tidak tampil kalau pemiliknya belum mengisinya. */
export function PublicContact({ space }: { space: Space }) {
  const t = useTranslations("space");
  const { public_phone: phone, owner_contact_email: email } = space;
  if (!phone && !email) return null;
  const whatsapp = phone && whatsappLink(phone);
  const icon = { className: "size-5 shrink-0", strokeWidth: 1.5, "aria-hidden": true };
  return (
    <div className="flex basis-full flex-wrap gap-3 border-t border-zinc-900/10 pt-4 dark:border-white/10">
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
