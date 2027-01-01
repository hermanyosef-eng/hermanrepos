import { UsersRound } from "lucide-react";

/** Cover komunitas, atau gradasi dengan ikon kalau belum ada. */
export function CommunityCover({ url, className }: { url: string; className: string }) {
  if (url) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={url} alt="" loading="lazy" className={`w-full object-cover ${className}`} />;
  }
  return (
    <span aria-hidden className={`grid w-full place-items-center bg-linear-to-br from-purple-700 to-zinc-900 text-white ${className}`}>
      <UsersRound className="size-10" strokeWidth={1.5} />
    </span>
  );
}
