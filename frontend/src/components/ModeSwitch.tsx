import { ArrowLeftRight } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";

// Violet dan lime ditulis langsung, karena text-brand di area space owner berwarna teal.
const MODES = {
  owner: {
    href: "/owner/dashboard",
    label: "switchToOwner",
    short: "switchToOwnerShort",
    color: "border-teal-600/25 bg-teal-500/15 text-teal-800 hover:bg-teal-500/25 dark:border-emerald-300/25 dark:bg-emerald-400/15 dark:text-emerald-300 dark:hover:bg-emerald-400/25",
  },
  customer: {
    href: "/",
    label: "switchToCustomer",
    short: "switchToCustomerShort",
    color: "border-violet-600/25 bg-violet-600/10 text-violet-700 hover:bg-violet-600/20 dark:border-[#CCFF00]/25 dark:bg-[#CCFF00]/10 dark:text-[#CCFF00] dark:hover:bg-[#CCFF00]/20",
  },
} as const;

/** Pindah antara area customer dan space owner. Garis di belakangnya memisahkan tombol ini dari ikon Pesan dan lonceng. */
export function ModeSwitch({ to }: { to: keyof typeof MODES }) {
  const t = useTranslations("nav");
  const { href, label, short, color } = MODES[to];
  return (
    <>
      <Link
        href={href}
        aria-label={t(label)}
        className={`glass-pill inline-flex h-10 shrink-0 items-center gap-1 px-1.5 text-xs font-semibold whitespace-nowrap transition-all duration-300 active:scale-[0.98] min-[360px]:gap-1.5 min-[360px]:px-2.5 md:px-4 md:text-sm ${color}`}
      >
        <ArrowLeftRight className="size-4 shrink-0" strokeWidth={1.75} aria-hidden />
        <span className="md:hidden">{t(short)}</span>
        <span className="max-md:hidden">{t(label)}</span>
      </Link>
      <span className="mx-1 h-5 w-px shrink-0 bg-zinc-300/60 dark:bg-white/15" aria-hidden />
    </>
  );
}
