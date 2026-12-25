import { guardedTitle, requireAccess } from "@/lib/guard";
import { MyBalance } from "./MyBalance";

export const generateMetadata = guardedTitle("myBalance", "member");

export default async function MyBalancePage() {
  await requireAccess("member");
  return <MyBalance />;
}
