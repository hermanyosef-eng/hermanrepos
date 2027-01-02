import type { Capability, Role, TicketRole, User } from "./types";

// Labelnya ada di messages: roles.*. Hanya untuk tampilan. Hak akses sebenarnya ditegakkan backend.
export const ROLES: Role[] = ["customer", "spaceowner", "co_admin", "superadmin"];

/** Nama host akun admin yang nama brand-nya kosong. Sama dengan OfficialName di auth-service. */
export const OFFICIAL_HOST = "LockinSpace Official";

export const isAdmin = (role?: TicketRole) => role === "superadmin" || role === "co_admin";

export const CAPABILITIES: Capability[] = ["spaces", "events", "experiences"];

type Partner = Pick<User, "role" | "is_spaceowner" | "partner_capabilities">;

/** Jenis hosting yang boleh dipakai akun. Admin boleh semuanya; sesi lama tanpa daftar mengikuti mode space owner. */
export function capabilities(user?: Partner): Capability[] {
  if (!user) return [];
  if (isAdmin(user.role)) return CAPABILITIES;
  return user.partner_capabilities ?? (user.is_spaceowner || user.role === "spaceowner" ? CAPABILITIES : []);
}

/** Boleh menyewakan space. */
export const canOwnSpaces = (user?: Partner) => capabilities(user).includes("spaces");

/** Punya minimal satu jenis hosting, jadi punya dashboard mitra. */
export const isPartner = (user?: Partner) => capabilities(user).length > 0;

/** Halaman pertama tiap jenis hosting. */
export const HOSTING_HOME: Record<Capability, string> = { spaces: "/owner/spaces", events: "/owner/events", experiences: "/owner/experiences" };

/** Hanya superadmin yang menjaga sistem: menambah admin dan mengubah tier komisi. Co-admin mengerjakan operasional harian. */
export const isSuperadmin = (role?: TicketRole) => role === "superadmin";

/** Co-admin tidak bisa mengelola akun admin lain. */
export const canManage = (me: { id: string; role: Role }, target: { id: string; role: Role }) =>
  me.role === "superadmin" || me.id === target.id || !isAdmin(target.role);
