import { Suspense } from "react";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { MyTickets } from "./MyTickets";

export const generateMetadata = guardedTitle("tickets", "member");

export default async function TicketsPage() {
  await requireAccess("member");
  return (
    <Suspense>
      <MyTickets />
    </Suspense>
  );
}
