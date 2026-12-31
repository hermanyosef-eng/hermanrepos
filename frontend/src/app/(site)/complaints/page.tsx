import { titled } from "@/lib/meta";
import { Complaints } from "./Complaints";

export const generateMetadata = titled("complaints");

export default function ComplaintsPage() {
  return <Complaints />;
}
