import { PRIVATE, titled } from "@/lib/meta";
import { StaffPortal } from "./StaffPortal";

export const generateMetadata = titled("staffCheckin", PRIVATE);

export default async function StaffCheckinPage({ params }: { params: Promise<{ code: string }> }) {
  return <StaffPortal code={(await params).code} />;
}
