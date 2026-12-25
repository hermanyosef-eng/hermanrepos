import { guardedTitle, requireAccess } from "@/lib/guard";
import { UserList } from "./UserList";

export const generateMetadata = guardedTitle("users", "admin");

export default async function AdminUsersPage() {
  await requireAccess("admin");
  return <UserList />;
}
