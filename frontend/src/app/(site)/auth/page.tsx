import { getTranslations } from "next-intl/server";
import { titled } from "@/lib/meta";
import { AuthForm } from "./AuthForm";

export const generateMetadata = titled("auth");

type Search = Promise<Record<string, string | string[] | undefined>>;

export default async function AuthPage({ searchParams }: { searchParams: Search }) {
  const { mode, role, next, verified } = await searchParams;
  const t = await getTranslations("auth");
  // Hanya path internal: cegah open redirect lewat ?next=//situs-lain.com
  const safeNext = typeof next === "string" && /^\/(?![/\\])/.test(next) ? next : undefined;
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
      <AuthForm
        initialMode={mode === "register" ? "register" : "login"}
        initialRole={role === "PROVIDER" ? "PROVIDER" : "RENTER"}
        next={safeNext}
      />
    </div>
  );
}
