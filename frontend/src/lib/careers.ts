import type { CareerStatus, EmploymentType } from "./types";

/** Daftar yang sama ada di models/career.go. */
export const EMPLOYMENT_TYPES = ["FULL_TIME", "PART_TIME", "CONTRACT", "INTERNSHIP"] as const satisfies readonly EmploymentType[];

export const CAREER_BADGE: Record<CareerStatus, string> = { active: "badge-success", expired: "badge-warning", inactive: "badge" };

/** Requirements ditulis satu poin per baris. Tanda poin yang ikut ditempel dibuang karena daftarnya sudah punya sendiri. */
export const requirementList = (text: string): string[] =>
  text
    .split("\n")
    .map((line) => line.replace(/^\s*[-*\u2022]\s+/, "").trim())
    .filter(Boolean);
