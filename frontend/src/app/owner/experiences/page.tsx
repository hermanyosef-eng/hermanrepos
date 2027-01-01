import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerExperiences } from "./OwnerExperiences";

export const generateMetadata = guardedTitle("ownerExperiences", "owner");

export default async function Page() {
  await requireAccess("owner");
  return <OwnerExperiences />;
}
