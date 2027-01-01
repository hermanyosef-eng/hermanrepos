import { Suspense } from "react";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { KycReviews } from "../kyc/KycReviews";

export const generateMetadata = guardedTitle("adminKyc", "admin");

export default async function AdminVerificationsPage() {
  await requireAccess("admin");
  return (
    <Suspense>
      <KycReviews />
    </Suspense>
  );
}
