import type { Room } from "./types";

/** Status ruangan yang masih perlu ditampilkan: sedang berlaku atau akan datang. undefined berarti tersedia. */
export function closureOf(room: Room, timeZone: string, now = new Date()) {
  if (!room.status || room.status === "AVAILABLE") return undefined;
  const today = new Intl.DateTimeFormat("en-CA", { timeZone }).format(now);
  if (room.closed_until && room.closed_until < today) return undefined;
  return { status: room.status, from: room.closed_from, until: room.closed_until, note: room.status_note, now: !room.closed_from || room.closed_from <= today };
}
