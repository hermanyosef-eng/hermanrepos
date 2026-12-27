"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { Modal } from "./Modal";

/** Memperingatkan sebelum isian yang belum disimpan hilang: saat tab ditutup atau dimuat ulang, dan saat link di halaman diklik. */
export function UnsavedGuard({ dirty, note }: { dirty: boolean; note: string }) {
  const t = useTranslations("editor");
  const router = useRouter();
  const [target, setTarget] = useState<string | null>(null);

  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    const onClick = (e: MouseEvent) => {
      const link = (e.target as Element).closest?.<HTMLAnchorElement>("a[href]");
      // Tab baru dan unduhan tidak meninggalkan halaman ini.
      if (!link || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || (link.target && link.target !== "_self") || link.hasAttribute("download")) return;
      const url = new URL(link.href);
      if (url.origin !== window.location.origin || url.pathname === window.location.pathname) return;
      e.preventDefault();
      e.stopPropagation(); // Sebelum sampai ke <Link>.
      setTarget(url.pathname + url.search + url.hash);
    };
    window.addEventListener("beforeunload", warn);
    document.addEventListener("click", onClick, true);
    return () => {
      window.removeEventListener("beforeunload", warn);
      document.removeEventListener("click", onClick, true);
    };
  }, [dirty]);

  if (!target) return null;
  return (
    <Modal title={t("leaveTitle")} onClose={() => setTarget(null)}>
      <p>{note}</p>
      <div className="flex flex-wrap gap-3">
        <button type="button" autoFocus className="btn-quiet px-6" onClick={() => setTarget(null)}>
          {t("backToEdit")}
        </button>
        <button type="button" className="btn-danger" onClick={() => router.push(target)}>
          {t("leave")}
        </button>
      </div>
    </Modal>
  );
}
