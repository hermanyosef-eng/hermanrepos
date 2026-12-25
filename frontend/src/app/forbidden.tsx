import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { SiteChrome } from "@/components/SiteChrome";
import { PRIVATE } from "@/lib/meta";
import SiteForbidden from "./(site)/forbidden";

export async function generateMetadata(): Promise<Metadata> {
  return { ...PRIVATE, title: (await getTranslations("forbidden"))("meta") };
}

/** Tampil dengan status 403 saat requireAccess() menolak halaman customer atau space owner. Area admin memakai 404. */
export default function Forbidden() {
  return (
    <SiteChrome>
      <SiteForbidden />
    </SiteChrome>
  );
}
