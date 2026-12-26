/** Waktu UTC dari backend menjadi isi datetime-local, menurut jam di perangkat ini. */
export function toInput(iso?: string | null): string {
  if (!iso) return "";
  const date = new Date(iso);
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
}

/** Kebalikannya. Kosong berarti tanpa batas waktu. */
export const fromInput = (value: string): string | null => (value ? new Date(value).toISOString() : null);
