import type { ReactNode } from "react";
import { requireAccess } from "@/lib/guard";
import { PRIVATE } from "@/lib/meta";
import { OwnerShell } from "./OwnerShell";

export const metadata = PRIVATE;

// Setiap page.tsx di bawahnya juga memanggil requireAccess, karena layout tidak dirender ulang saat berpindah halaman.
export default async function OwnerLayout({ children }: { children: ReactNode }) {
  await requireAccess("partner");
  return <OwnerShell>{children}</OwnerShell>;
}
