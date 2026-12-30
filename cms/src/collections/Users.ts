import type { CollectionConfig } from "payload";

/** Pengelola konten. Terpisah dari akun LockinSpace. */
export const Users: CollectionConfig = {
  slug: "users",
  auth: { maxLoginAttempts: 5, lockTime: 10 * 60_000 },
  admin: { useAsTitle: "email" },
  fields: [],
};
