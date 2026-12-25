/** Angka merah di sudut ikon navbar. Jumlahnya dibacakan lewat aria-label tombolnya. */
export function CountBadge({ count }: { count: number }) {
  if (!count) return null;
  return (
    <span className="absolute top-0.5 end-0.5 min-w-5 rounded-full bg-danger px-1 text-center text-xs leading-5 font-semibold text-white" aria-hidden>
      {count > 99 ? "99+" : count}
    </span>
  );
}
