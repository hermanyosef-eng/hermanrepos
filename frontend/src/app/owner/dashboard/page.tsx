import { redirect } from "next/navigation";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerDashboard } from "./OwnerDashboard";

export const generateMetadata = guardedTitle("ownerDashboard", "owner");

export default async function OwnerDashboardPage({ searchParams }: { searchParams: Promise<{ tab?: string | string[] }> }) {
  await requireAccess("owner");
  // Alamat lama dari sebelum daftar space dan keuangan punya halaman sendiri.
  const { tab } = await searchParams;
  if (tab === "spaces" || tab === "finance") redirect(`/owner/${tab}`);
  return <OwnerDashboard />;
}
