import { Suspense } from "react";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { KycReviews } from "./KycReviews";

export const generateMetadata = guardedTitle("adminKyc", "admin");

export default async function AdminKycPage() {
  await requireAccess("admin");
  return (
    <Suspense>
      <KycReviews />
    </Suspense>
  );
}
