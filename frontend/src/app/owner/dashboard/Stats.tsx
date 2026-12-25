/** Deretan angka ringkasan dalam satu panel. */
export function Stats({ items }: { items: { label: string; value: string; note?: string }[] }) {
  return (
    <dl className="glass-panel flex flex-wrap gap-x-12 gap-y-5 p-6 sm:p-8">
      {items.map((i) => (
        <div key={i.label} className="flex flex-col">
          <dt className="text-sm text-zinc-500 dark:text-zinc-400">{i.label}</dt>
          <dd className="text-3xl font-semibold tabular-nums">{i.value}</dd>
          {i.note && <dd className="text-sm text-zinc-500 dark:text-zinc-400">{i.note}</dd>}
        </div>
      ))}
    </dl>
  );
}

export const TABLE = "w-full text-start [&_td]:border-t [&_td]:border-zinc-900/10 [&_td]:px-3 [&_td]:py-3 [&_th]:px-3 [&_th]:py-3 [&_th]:font-semibold [&_th]:whitespace-nowrap dark:[&_td]:border-white/10";
