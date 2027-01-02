import type { Community } from "@/lib/community";
import { Avatar } from "./Avatar";

/** Deretan foto beberapa anggota yang saling menumpuk, ditutup jumlah sisanya. Jumlah anggota tertulis di dekatnya. */
export function MemberFaces({ community: c, size = "xs" }: { community: Community; size?: "xs" | "sm" }) {
  const faces = c.faces ?? [];
  if (faces.length === 0) return null;
  const rest = c.member_count - faces.length;
  return (
    <span aria-hidden className="flex items-center -space-x-1.5 rtl:space-x-reverse">
      {faces.map((f, i) => (
        <span key={i} className="rounded-full ring-2 ring-white dark:ring-zinc-900">
          <Avatar name={[...f.initials.replaceAll(" ", "")].join(" ")} url={f.avatar_url} size={size} />
        </span>
      ))}
      {rest > 0 && (
        <span className={`grid place-items-center rounded-full bg-zinc-200 text-xs font-semibold ring-2 ring-white dark:bg-zinc-700 dark:ring-zinc-900 ${size === "xs" ? "size-7" : "size-9"}`}>+{rest}</span>
      )}
    </span>
  );
}
