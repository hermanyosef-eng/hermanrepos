import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerExperiences } from "./OwnerExperiences";

export const generateMetadata = guardedTitle("ownerExperiences", "experiences");

export default async function Page() {
  await requireAccess("experiences");
  return <OwnerExperiences />;
}
