import { guardedTitle, requireAccess } from "@/lib/guard";
import { MyBookings } from "./MyBookings";

export const generateMetadata = guardedTitle("myBookings", "member");

export default async function MyBookingsPage() {
  await requireAccess("member");
  return <MyBookings />;
}
