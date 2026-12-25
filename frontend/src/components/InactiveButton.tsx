import { useTranslations } from "next-intl";

/** Pengganti tombol booking saat pemilik space nonaktif. */
export function InactiveButton({ className = "px-6 py-3" }: { className?: string }) {
  const t = useTranslations("space");
  return (
    <button
      type="button"
      disabled
      className={`inline-flex cursor-not-allowed items-center justify-center rounded-full bg-zinc-300 font-semibold opacity-45 dark:bg-zinc-600 dark:opacity-40 ${className}`}
    >
      {t("inactive")}
    </button>
  );
}
