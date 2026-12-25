import { redirect } from "next/navigation";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerDashboard } from "./OwnerDashboard";

export const generateMetadata = guardedTitle("ownerDashboard", "owner");

export default async function OwnerDashboardPage({ searchParams }: { searchParams: Promise<{ tab?: string | string[] }> }) {
  await requireAccess("owner");
  // Alamat lama dari sebelum daftar space punya halaman sendiri.
  if ((await searchParams).tab === "spaces") redirect("/owner/spaces");
  return <OwnerDashboard />;
}
