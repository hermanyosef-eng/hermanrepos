import { redirect } from "next/navigation";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { CAPABILITIES, capabilities, HOSTING_HOME } from "@/lib/roles";
import { safeNext } from "@/lib/safeNext";
import { Onboarding } from "../owner/onboarding/Onboarding";

export const generateMetadata = guardedTitle("ownerOnboarding", "member");

/** Mengaktifkan jenis hosting (?goals=spaces,events). Yang sudah punya semuanya langsung ke tujuannya. */
export default async function BecomeSpaceownerPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  await requireAccess("member");
  const query = await searchParams;
  const next = safeNext(query.next);
  const asked = typeof query.goals === "string" ? query.goals.split(",") : [];
  let goals = CAPABILITIES.filter((c) => asked.includes(c));
  // Tanpa pilihan, ditebak dari halaman yang dituju; bawaannya menyewakan space.
  if (goals.length === 0) goals = [CAPABILITIES.find((c) => next?.startsWith(HOSTING_HOME[c])) ?? "spaces"];
  const target = next ?? HOSTING_HOME[goals[0]];
  const enabled = capabilities((await getViewer()) ?? undefined);
  if (goals.every((g) => enabled.includes(g))) redirect(target);
  return <Onboarding next={target} goals={goals} />;
}
