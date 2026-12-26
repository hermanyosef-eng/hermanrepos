import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerReviews } from "./OwnerReviews";

export const generateMetadata = guardedTitle("ownerReviews", "owner");

export default async function OwnerReviewsPage() {
  await requireAccess("owner");
  return <OwnerReviews />;
}
