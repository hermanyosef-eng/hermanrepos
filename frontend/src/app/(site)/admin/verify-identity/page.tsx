import { redirect } from "next/navigation";
import { GATE_PAGES } from "@/lib/adminGate";
import { requireAdminStep } from "@/lib/guard";
import { PRIVATE, titled } from "@/lib/meta";
import { VerifyIdentity } from "./VerifyIdentity";

export async function generateMetadata() {
  await requireAdminStep();
  return titled("verifyIdentity", PRIVATE)();
}

export default async function VerifyIdentityPage() {
  const { role, gate } = await requireAdminStep();
  if (role === "superadmin") redirect("/admin");
  if (gate === "PASSWORD_CHANGE_REQUIRED") redirect(GATE_PAGES[gate]);
  return <VerifyIdentity />;
}
