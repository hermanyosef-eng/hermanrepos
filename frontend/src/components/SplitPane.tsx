import type { ReactNode } from "react";

/** Satu panel kaca berisi daftar di kiri dan isi di kanan. Di layar kecil hanya salah satunya yang tampil. */
export function SplitPane({ list, detail, showDetail }: { list: ReactNode; detail: ReactNode; showDetail: boolean }) {
  return (
    <div className="glass-panel grid h-[calc(100dvh-15rem)] min-h-[30rem] overflow-hidden lg:grid-cols-[21rem_1fr]">
      <div className={`min-h-0 flex-col overflow-y-auto border-zinc-900/10 p-2 lg:flex lg:border-e dark:border-white/10 ${showDetail ? "hidden" : "flex"}`}>{list}</div>
      <div className={`min-h-0 min-w-0 flex-col lg:flex ${showDetail ? "flex" : "hidden"}`}>{detail}</div>
    </div>
  );
}

export const PANE_ITEM =
  "grid grid-cols-1 gap-1 rounded-2xl px-4 py-3 transition-all duration-300 hover:bg-zinc-900/[0.05] aria-[current=true]:bg-zinc-900/[0.08] dark:hover:bg-white/[0.07] dark:aria-[current=true]:bg-white/[0.12]";
