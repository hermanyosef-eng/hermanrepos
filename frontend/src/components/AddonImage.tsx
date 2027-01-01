import { Camera, Gamepad2, Guitar, Package, UtensilsCrossed } from "lucide-react";
import type { AddonCategory } from "@/lib/types";

export const ICONS = { music_gear: Guitar, photo_gear: Camera, food_beverage: UtensilsCrossed, games_equipment: Gamepad2, other: Package };

/** Foto item, atau ikon kategorinya kalau pemiliknya tidak memasang foto. */
export function AddonImage({ url, category, className }: { url: string; category: AddonCategory; className: string }) {
  if (url) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={url} alt="" className={`shrink-0 rounded-2xl object-cover ${className}`} />;
  }
  const Icon = ICONS[category] ?? Package;
  return (
    <span aria-hidden className={`flex shrink-0 items-center justify-center rounded-2xl bg-brand/10 ${className}`}>
      <Icon className="size-1/2 max-h-12 max-w-12" strokeWidth={1.5} />
    </span>
  );
}
