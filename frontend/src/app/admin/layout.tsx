import type { ReactNode } from "react";
import { requireAccess } from "@/lib/guard";
import { PRIVATE } from "@/lib/meta";
import { AdminShell } from "./AdminShell";

export const metadata = PRIVATE;

// Setiap page.tsx di bawahnya juga memanggil requireAccess, karena layout tidak dirender ulang saat berpindah halaman.
export default async function AdminLayout({ children }: { children: ReactNode }) {
  await requireAccess("admin");
  return <AdminShell>{children}</AdminShell>;
}
