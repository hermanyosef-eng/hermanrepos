import type { Country } from "./address";
import type { IdentityDocument } from "./region-config";
import type { DocumentType } from "./types";

export const numberPattern = ({ min, max, digits }: Pick<IdentityDocument, "min" | "max" | "digits">) =>
  `${digits ? "[0-9]" : "[A-Za-z0-9]"}{${min === max ? min : `${min},${max}`}}`;

/** Kunci terjemahan untuk pilihan di dropdown, dengan nama asli dokumennya kalau ada. Label lain memakai nama pendek document.<jenis>. */
export function optionLabel(country: Country, type: DocumentType) {
  if (type === "KTP") return "documentLong.ID_KTP";
  if (type === "MY_NUMBER") return "documentLong.JP_MY_NUMBER";
  if (type === "RESIDENCE_CARD") return "documentLong.JP_RESIDENCE_CARD";
  if (type === "DRIVER_LICENSE") return country === "JP" ? "documentLong.JP_DRIVER_LICENSE" : "documentLong.AU_DRIVER_LICENSE";
  return `document.${type}` as const;
}
