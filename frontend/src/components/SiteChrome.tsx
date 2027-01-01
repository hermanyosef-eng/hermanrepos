import type { ReactNode } from "react";
import { InstallApp } from "./InstallApp";
import { ProfileGate } from "./ProfileGate";
import { TabBar } from "./TabBar";
import { SiteFooter } from "./SiteFooter";
import { SiteHeader } from "./SiteHeader";

/** Navbar dan footer publik. Dipakai app/(site)/layout.tsx, halaman 404, dan halaman error. Area admin punya sidebar sendiri. */
export function SiteChrome({ children }: { children: ReactNode }) {
  return (
    <>
      <ProfileGate />
      <SiteHeader />
      <main className="mx-auto w-full max-w-[88rem] flex-1 px-3 pt-8 pb-16 sm:px-6 xl:px-0">{children}</main>
      <InstallApp />
      <SiteFooter />
      <TabBar area="site" />
    </>
  );
}
