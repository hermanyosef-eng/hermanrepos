import { guardedTitle, requireAccess } from "@/lib/guard";
import { InviteAdmin } from "./InviteAdmin";

export const generateMetadata = guardedTitle("adminInvitations", "superadmin");

export default async function AdminInvitationsPage() {
  await requireAccess("superadmin");
  return <InviteAdmin />;
}
