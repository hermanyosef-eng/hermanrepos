import type { Role, TicketRole, User } from "./types";

// Labelnya ada di messages: roles.*. Hanya untuk tampilan. Hak akses sebenarnya ditegakkan backend.
export const ROLES: Role[] = ["customer", "spaceowner", "co_admin", "superadmin"];

/** Nama host akun admin yang nama brand-nya kosong. Sama dengan OfficialName di auth-service. */
export const OFFICIAL_HOST = "LockinSpace Official";

export const isAdmin = (role?: TicketRole) => role === "superadmin" || role === "co_admin";

/** Pemilik space, admin, dan customer yang sudah mengaktifkan mode space owner. Sesi lama belum punya is_spaceowner. */
export const canOwnSpaces = (user?: Pick<User, "role" | "is_spaceowner">) =>
  !!user && (user.is_spaceowner || user.role === "spaceowner" || isAdmin(user.role));

/** Hanya superadmin yang menjaga sistem: menambah admin dan mengubah tier komisi. Co-admin mengerjakan operasional harian. */
export const isSuperadmin = (role?: TicketRole) => role === "superadmin";

/** Co-admin tidak bisa mengelola akun admin lain. */
export const canManage = (me: { id: string; role: Role }, target: { id: string; role: Role }) =>
  me.role === "superadmin" || me.id === target.id || !isAdmin(target.role);
