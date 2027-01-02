import { redirect } from "next/navigation";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { capabilities, HOSTING_HOME } from "@/lib/roles";
import { OwnerDashboard } from "./OwnerDashboard";

export const generateMetadata = guardedTitle("ownerDashboard", "partner");

export default async function OwnerDashboardPage({ searchParams }: { searchParams: Promise<{ tab?: string | string[] }> }) {
  await requireAccess("partner");
  // Ringkasan dashboard tentang space. Mitra tanpa space langsung ke halaman hostingnya.
  const [first] = capabilities((await getViewer()) ?? undefined);
  if (first && first !== "spaces") redirect(HOSTING_HOME[first]);
  // Alamat lama dari sebelum daftar space dan keuangan punya halaman sendiri.
  const { tab } = await searchParams;
  if (tab === "spaces" || tab === "finance") redirect(`/owner/${tab}`);
  return <OwnerDashboard />;
}
