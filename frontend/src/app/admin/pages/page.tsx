import { guardedTitle, requireAccess } from "@/lib/guard";
import { PayloadNotice } from "@/components/PayloadNotice";
import { PagesAdmin } from "./PagesAdmin";

export const generateMetadata = guardedTitle("sitePages", "admin");

export default async function SitePagesPage() {
  await requireAccess("admin");
  return (
    <>
      <PayloadNotice />
      <PagesAdmin />
    </>
  );
}
