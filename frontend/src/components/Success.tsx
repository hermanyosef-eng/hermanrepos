export function Success({ children }: { children: string | null }) {
  // Wadahnya selalu ada supaya pembaca layar mengumumkan isinya saat muncul.
  return (
    <div role="status">
      {children && (
        <p className="rounded-2xl bg-emerald-500/15 p-4 font-semibold text-emerald-900 dark:text-emerald-200 transition-all duration-300 starting:-translate-y-1 starting:opacity-0">
          {children}
        </p>
      )}
    </div>
  );
}
