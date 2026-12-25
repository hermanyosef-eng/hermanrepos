import { Suspense } from "react";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { AdminTickets } from "./AdminTickets";

export const generateMetadata = guardedTitle("adminTickets", "admin");

export default async function AdminTicketsPage() {
  await requireAccess("admin");
  return (
    <Suspense>
      <AdminTickets />
    </Suspense>
  );
}
