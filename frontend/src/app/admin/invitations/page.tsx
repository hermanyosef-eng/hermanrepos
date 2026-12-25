import { guardedTitle, requireAccess } from "@/lib/guard";
import { InviteAdmin } from "./InviteAdmin";

export const generateMetadata = guardedTitle("adminInvitations", "admin");

export default async function AdminInvitationsPage() {
  await requireAccess("admin");
  return <InviteAdmin />;
}
