import { ForbiddenState } from "@/components/ForbiddenState";
import { CheckSession } from "@/components/CheckSession";
import { getViewer } from "@/lib/guard";

/** 403 untuk halaman di dalam (site). Navbar dan footer sudah dipasang layout-nya. */
export default async function SiteForbidden() {
  const viewer = await getViewer();
  return (
    <>
      <CheckSession />
      <ForbiddenState reason={viewer ? "owner" : "guest"} />
    </>
  );
}
