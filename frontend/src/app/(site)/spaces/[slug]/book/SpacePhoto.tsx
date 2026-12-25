import { ChevronLeft } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useCategoryName } from "@/lib/useCategoryName";
import type { Space } from "@/lib/types";

/** Foto space dengan nama di atasnya dan tombol kembali ala iOS. */
export function SpacePhoto({ space }: { space: Space }) {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const photo = space.media.find((m) => m.media_type === "IMAGE");
  return (
    <div className="relative h-36 overflow-hidden rounded-[24px] bg-ink text-white sm:h-56 lg:col-start-2 lg:row-start-1">
      {photo && <img src={photo.url} alt="" className="size-full object-cover" />}
      <div className="absolute inset-0 bg-linear-to-t from-black/75 via-black/20 to-transparent" />
      <Link
        href={`/spaces/${space.slug}`}
        aria-label={t("booking.backTo", { space: space.title })}
        className="absolute top-3 start-3 grid size-11 place-items-center rounded-full bg-black/35 backdrop-blur-xl transition-all duration-300 hover:bg-black/50 active:scale-[0.94]"
      >
        <ChevronLeft strokeWidth={1.75} aria-hidden className="-ms-0.5 rtl:-scale-x-100" />
      </Link>
      <div className="absolute inset-x-5 bottom-4">
        <p className="text-xl font-semibold tracking-[-0.02em]">{space.title}</p>
        <p className="text-white/85">
          {t("space.categoryIn", { category: categoryName(space.category_slug, space.category_name), city: space.location_city })}
        </p>
      </div>
    </div>
  );
}
