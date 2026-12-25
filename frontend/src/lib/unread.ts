import type { ConversationView } from "./types";

const EVENT = "lockinspace:unread";

/** Pesan belum dibaca di semua percakapan. Percakapan yang sedang dibuka tidak dihitung. */
export const countUnread = (list: ConversationView[], openId?: string | null) =>
  list.reduce((sum, c) => (c.id === openId ? sum : sum + c.unread_count), 0);

/** Halaman Pesan sudah memuat daftarnya sendiri, jadi angkanya dibagikan ke navbar tanpa request tambahan. */
export const announceUnread = (count: number) => window.dispatchEvent(new CustomEvent(EVENT, { detail: count }));

export function onUnread(listener: (count: number) => void) {
  const handle = (e: Event) => listener((e as CustomEvent<number>).detail);
  window.addEventListener(EVENT, handle);
  return () => window.removeEventListener(EVENT, handle);
}
