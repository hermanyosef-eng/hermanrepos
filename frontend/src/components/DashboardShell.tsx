"use client";

import { ArrowLeft, Menu } from "lucide-react";
import Link from "next/link";
import { useState, type ComponentProps, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { DashboardMenu } from "./DashboardMenu";
import { LanguageSwitcher } from "./LanguageSwitcher";
import { MessageBox } from "./MessageBox";
import { NotificationBell } from "./NotificationBell";
import { Sidebar, type SidebarProps } from "./Sidebar";
import { SidebarDrawer } from "./SidebarDrawer";
import { ThemeToggle } from "./ThemeToggle";

interface Props {
  /** Menentukan warna aksi seluruh area; nilainya di globals.css. */
  mode: "owner" | "admin";
  title: string;
  /** Tautan ke halaman induk, sebaris dengan judul. */
  back?: { href: string; label: string };
  menu: Pick<ComponentProps<typeof DashboardMenu>, "badge" | "profileHref">;
  sidebar: Omit<SidebarProps, "onNavigate">;
  children: ReactNode;
}

/** Kerangka area kerja: sidebar di sisi awal, top bar, lalu isi. Di layar kecil sidebar menjadi drawer. */
export function DashboardShell({ mode, title, back, menu, sidebar, children }: Props) {
  const t = useTranslations("nav");
  const [open, setOpen] = useState(false);
  const exit = sidebar.back;
  return (
    <div data-mode={mode} className="mx-auto flex w-full max-w-[100rem] flex-1 items-start gap-6 p-3 sm:p-6">
      <aside className="glass-panel sticky top-6 hidden h-[calc(100dvh-3rem)] w-64 shrink-0 p-4 lg:block">
        <Sidebar {...sidebar} />
      </aside>
      {open && (
        <SidebarDrawer label={sidebar.label} onClose={() => setOpen(false)}>
          <Sidebar {...sidebar} onNavigate={() => setOpen(false)} />
        </SidebarDrawer>
      )}
      <div className="grid min-w-0 flex-1 grid-cols-1 gap-5">
        <header className={`glass-pill sticky top-3 z-40 flex min-h-15 items-center gap-1 px-2 sm:top-6 ${back ? "" : "lg:ps-6"}`}>
          <button
            type="button"
            aria-label={t("openMenu")}
            aria-expanded={open}
            onClick={() => setOpen(true)}
            className="grid size-11 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] lg:hidden dark:hover:bg-white/10"
          >
            <Menu className="size-5" strokeWidth={1.5} aria-hidden />
          </button>
          {back && (
            <Link href={back.href} aria-label={back.label} className="btn-quiet me-2 shrink-0 gap-2 max-md:size-11 max-md:p-0">
              <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
              <span className="max-md:hidden">{back.label}</span>
            </Link>
          )}
          <h1 className="min-w-0 flex-1 truncate text-lg md:text-xl">{title}</h1>
          <MessageBox />
          <NotificationBell />
          {/* Di ponsel tidak muat; keduanya pindah ke drawer. */}
          <div className="flex items-center gap-1 max-sm:hidden">
            <LanguageSwitcher />
            <ThemeToggle />
          </div>
          <DashboardMenu {...menu} back={exit} />
        </header>
        {exit.prominent && (
          <Link href="/" className="btn-quiet min-h-11 gap-2 justify-self-start lg:hidden">
            <exit.icon className="size-5" strokeWidth={1.5} aria-hidden />
            {exit.label}
          </Link>
        )}
        <main className="min-w-0 pb-6">{children}</main>
      </div>
    </div>
  );
}
