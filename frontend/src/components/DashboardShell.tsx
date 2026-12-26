"use client";

import { ArrowLeft, Menu } from "lucide-react";
import Link from "next/link";
import { useState, type ComponentProps, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { DashboardMenu } from "./DashboardMenu";
import { LanguageSwitcher } from "./LanguageSwitcher";
import { MessageBox } from "./MessageBox";
import { ModeSwitch } from "./ModeSwitch";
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
  menu: Pick<ComponentProps<typeof DashboardMenu>, "badge" | "profileHref" | "profileLabel">;
  sidebar: Omit<SidebarProps, "onNavigate">;
  children: ReactNode;
}

/** Kerangka area kerja: sidebar di sisi awal, top bar, lalu isi. Di layar kecil sidebar menjadi drawer. */
export function DashboardShell({ mode, title, back, menu, sidebar, children }: Props) {
  const t = useTranslations("nav");
  const [open, setOpen] = useState(false);
  // Di ponsel tombol pindah mode memakai tempat judul, jadi judulnya turun ke baris kedua.
  const owner = mode === "owner";
  const second = owner ? "max-sm:order-last" : "";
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
        <header className={`glass-pill sticky top-3 z-40 flex min-h-15 items-center gap-1 px-2 sm:top-6 ${back ? "" : "lg:ps-6"} ${owner ? "max-sm:flex-wrap max-sm:gap-x-0 max-sm:rounded-[28px] max-sm:py-2" : ""}`}>
          <button
            type="button"
            aria-label={t("openMenu")}
            aria-expanded={open}
            onClick={() => setOpen(true)}
            className="grid size-11 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] lg:hidden dark:hover:bg-white/10"
          >
            <Menu className="size-5" strokeWidth={1.5} aria-hidden />
          </button>
          {/* Pemisah baris, supaya tombol kembali tidak naik ke baris pertama saat tempatnya cukup. */}
          {owner && back && <span className="order-last basis-full sm:hidden" aria-hidden />}
          {back && (
            <Link href={back.href} aria-label={back.label} className={`btn-quiet me-2 shrink-0 gap-2 max-md:size-11 max-md:p-0 ${second}`}>
              <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
              <span className="max-md:hidden">{back.label}</span>
            </Link>
          )}
          <h1 className={`min-w-0 flex-1 truncate text-lg md:text-xl ${second} ${owner ? (back ? "max-sm:basis-[calc(100%-4rem)]" : "max-sm:basis-full max-sm:px-3") : ""}`}>{title}</h1>
          {owner && <span className="flex-1 sm:hidden" aria-hidden />}
          {owner && <ModeSwitch to="customer" />}
          <MessageBox />
          <NotificationBell />
          {/* Di ponsel tidak muat; keduanya pindah ke drawer. */}
          <div className="flex items-center gap-1 max-sm:hidden">
            <LanguageSwitcher />
            <ThemeToggle />
          </div>
          <DashboardMenu {...menu} back={sidebar.back} />
        </header>
        <main className="min-w-0 pb-6">{children}</main>
      </div>
    </div>
  );
}
