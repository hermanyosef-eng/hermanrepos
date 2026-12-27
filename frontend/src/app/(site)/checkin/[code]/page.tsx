import { redirect } from "next/navigation";
import { getViewer } from "@/lib/guard";
import { PRIVATE, titled } from "@/lib/meta";
import { SelfCheckin } from "./SelfCheckin";

export const generateMetadata = titled("selfCheckin", PRIVATE);

/** Dibuka dari QR yang ditempel di lokasi. */
export default async function SelfCheckinPage({ params }: { params: Promise<{ code: string }> }) {
  const { code } = await params;
  if (!(await getViewer())) redirect(`/auth?next=${encodeURIComponent(`/checkin/${encodeURIComponent(code)}`)}`);
  return <SelfCheckin code={code} />;
}
