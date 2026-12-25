import { embedUrl, type Point } from "@/lib/maps";

export function MapEmbed({ point, title }: { point: Point; title: string }) {
  return (
    <iframe
      src={embedUrl(point)}
      title={title}
      loading="lazy"
      allowFullScreen
      referrerPolicy="strict-origin-when-cross-origin"
      className="h-72 w-full rounded-[24px] bg-zinc-900/[0.05] dark:bg-white/10"
    />
  );
}
