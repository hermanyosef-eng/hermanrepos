import type { Country } from "./address";
import type { DocumentType } from "./types";

/** Dokumen yang diterima tiap negara; yang pertama menjadi pilihan awal. Aturannya sama dengan models/identity.go di auth-service. */
export const DOCUMENTS = {
  ID: ["KTP", "PASSPORT"],
  AU: ["DRIVER_LICENSE", "PASSPORT", "PHOTO_ID"],
  JP: ["MY_NUMBER", "DRIVER_LICENSE", "RESIDENCE_CARD", "PASSPORT"],
} as const satisfies Record<Country, readonly DocumentType[]>;

interface NumberFormat {
  min: number;
  max: number;
  digits: boolean;
  example: string;
}

export function numberFormat(country: Country, type: DocumentType): NumberFormat {
  if (type === "PASSPORT") return { min: 6, max: 9, digits: false, example: "A1234567" };
  if (type === "KTP") return { min: 16, max: 16, digits: true, example: "3201010101900001" };
  if (type === "RESIDENCE_CARD") return { min: 12, max: 12, digits: false, example: "AB12345678CD" };
  if (country === "JP") return { min: 12, max: 12, digits: true, example: "123456789012" };
  return { min: 6, max: 12, digits: false, example: "12345678" };
}

export const numberPattern = ({ min, max, digits }: NumberFormat) => `${digits ? "[0-9]" : "[A-Za-z0-9]"}{${min === max ? min : `${min},${max}`}}`;

/** Kunci terjemahan untuk pilihan di dropdown, dengan nama asli dokumennya kalau ada. Label lain memakai nama pendek document.<jenis>. */
export function optionLabel(country: Country, type: DocumentType) {
  if (type === "KTP") return "documentLong.ID_KTP";
  if (type === "MY_NUMBER") return "documentLong.JP_MY_NUMBER";
  if (type === "RESIDENCE_CARD") return "documentLong.JP_RESIDENCE_CARD";
  if (type === "DRIVER_LICENSE") return country === "JP" ? "documentLong.JP_DRIVER_LICENSE" : "documentLong.AU_DRIVER_LICENSE";
  return `document.${type}` as const;
}
