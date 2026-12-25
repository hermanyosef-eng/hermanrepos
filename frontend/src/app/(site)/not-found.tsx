import Link from "next/link";
import { useTranslations } from "next-intl";
import { RestoreSession } from "@/components/RestoreSession";

/** 404 tanpa navbar dan footer, karena layout (site) sudah memasangnya. Tampil juga untuk halaman admin yang dibuka tanpa akses, jadi isinya tidak boleh menyebut soal izin atau login. */
export default function SiteNotFound() {
  const t = useTranslations("notFound");
  return (
    <>
      <RestoreSession />
      <div className="glass-panel mx-auto mt-6 grid max-w-xl justify-items-center gap-3 px-6 py-14 text-center sm:px-12">
        <p className="text-8xl font-semibold tracking-[-0.04em] text-brand tabular-nums sm:text-9xl" aria-hidden>
          404
        </p>
        <h1>{t("title")}</h1>
        <p className="mb-4 text-pretty text-zinc-600 dark:text-zinc-300">{t("body")}</p>
        <Link href="/" className="btn">
          {t("action")}
        </Link>
      </div>
    </>
  );
}
