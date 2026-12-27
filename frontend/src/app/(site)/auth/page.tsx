import Link from "next/link";
import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { getViewer } from "@/lib/guard";
import { titled } from "@/lib/meta";
import { safeNext } from "@/lib/safeNext";
import { AuthForm } from "./AuthForm";

export const generateMetadata = titled("auth");

// Alasan yang dikirim auth-service saat login provider gagal.
const OAUTH_ERRORS: Record<string, "OAUTH_FAILED" | "OAUTH_UNAVAILABLE" | "OAUTH_TAKEN" | "ACCOUNT_INACTIVE" | undefined> = {
  failed: "OAUTH_FAILED",
  unavailable: "OAUTH_UNAVAILABLE",
  taken: "OAUTH_TAKEN",
  inactive: "ACCOUNT_INACTIVE",
};

type Search = Promise<Record<string, string | string[] | undefined>>;

export default async function AuthPage({ searchParams }: { searchParams: Search }) {
  const { mode, role, next, verified, oauth } = await searchParams;
  const viewer = await getViewer();
  // Yang sudah login cukup meng-upgrade akunnya, tidak perlu mendaftar lagi.
  if (viewer && mode === "register" && role === "PROVIDER") redirect("/become-spaceowner");
  const wanted = safeNext(next);
  const home = wanted && !/^\/auth(?![\w-])/.test(wanted) ? wanted : "/explore";
  // Hasil konfirmasi email dan login provider tetap dibacakan dulu.
  if (viewer && !verified && !oauth) redirect(home);
  const t = await getTranslations("auth");
  const errors = await getTranslations("errors");
  const oauthError = typeof oauth === "string" ? OAUTH_ERRORS[oauth] : undefined;
  return (
    <div className="mx-auto max-w-lg py-6">
      {verified === "1" && (
        <p role="status" className="mb-4 rounded-2xl bg-emerald-500/15 p-4 font-semibold text-emerald-900 dark:text-emerald-200">
          {t("verified")}
        </p>
      )}
      {verified === "0" && (
        <p role="alert" className="mb-4 rounded-2xl bg-danger/10 p-4 text-rose-800 dark:bg-danger-soft/15 dark:text-rose-200 font-semibold">
          {t("notVerified")}
        </p>
      )}
      {oauthError && (
        <p role="alert" className="mb-4 rounded-2xl bg-danger/10 p-4 text-rose-800 dark:bg-danger-soft/15 dark:text-rose-200 font-semibold">
          {errors(oauthError)}
        </p>
      )}
      {viewer ? (
        <Link href={home} className="btn">
          {t("continue")}
        </Link>
      ) : (
        <AuthForm initialMode={mode === "register" ? "register" : "login"} initialRole={role === "PROVIDER" ? "PROVIDER" : "RENTER"} next={wanted} />
      )}
    </div>
  );
}
