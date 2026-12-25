import { redirect } from "next/navigation";
import { requireAdminStep } from "@/lib/guard";
import { PRIVATE, titled } from "@/lib/meta";
import { ForcePasswordChange } from "./ForcePasswordChange";

export async function generateMetadata() {
  await requireAdminStep();
  return titled("forcePassword", PRIVATE)();
}

export default async function ForcePasswordChangePage() {
  const { gate } = await requireAdminStep();
  if (gate !== "PASSWORD_CHANGE_REQUIRED") redirect("/admin");
  return <ForcePasswordChange />;
}
