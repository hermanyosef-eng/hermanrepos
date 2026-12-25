import { ForbiddenState } from "@/components/ForbiddenState";
import { RestoreSession } from "@/components/RestoreSession";
import { getViewer } from "@/lib/guard";

/** 403 untuk halaman di dalam (site). Navbar dan footer sudah dipasang layout-nya. */
export default async function SiteForbidden() {
  const viewer = await getViewer();
  return (
    <>
      <RestoreSession />
      <ForbiddenState reason={viewer ? "owner" : "guest"} />
    </>
  );
}
