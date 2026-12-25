import { guardedTitle, requireAccess } from "@/lib/guard";
import { safeNext } from "@/lib/safeNext";
import { CompleteProfileForm } from "./CompleteProfileForm";

export const generateMetadata = guardedTitle("completeProfile", "member");

export default async function CompleteProfilePage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  await requireAccess("member");
  return <CompleteProfileForm next={safeNext((await searchParams).next) ?? "/explore"} />;
}
