import { guardedTitle, requireAccess } from "@/lib/guard";
import { MyJobs } from "./MyJobs";

export const generateMetadata = guardedTitle("talentJobs", "member");

export default async function MyJobsPage() {
  await requireAccess("member");
  return <MyJobs />;
}
