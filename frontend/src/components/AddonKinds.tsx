import { useTranslations } from "next-intl";
import type { AddonCategory } from "@/lib/types";
import { ICONS } from "./AddonImage";

/** Ikon kecil jenis add-on yang tersedia di sebuah space; ditaruh di atas foto. */
export function AddonKinds({ kinds }: { kinds?: AddonCategory[] }) {
  const t = useTranslations("addons");
  if (!kinds?.length) return null;
  return (
    <span className="flex gap-1 rounded-full bg-black/50 px-2 py-1 text-white backdrop-blur-md">
      {kinds.map((kind) => {
        const Icon = ICONS[kind] ?? ICONS.other;
        return (
          <span key={kind} title={t(`category-${kind}`)}>
            <Icon className="size-4" strokeWidth={1.75} aria-hidden />
            <span className="sr-only">{t(`category-${kind}`)}</span>
          </span>
        );
      })}
    </span>
  );
}
