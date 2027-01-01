/** Lama acara dalam hari kalender. Acara yang lewat tengah malam tapi kurang dari 24 jam tetap dihitung sehari. */
export function eventDays(start: string, end: string): number {
  const from = Date.parse(`${start}:00Z`);
  const to = Date.parse(`${end}:00Z`);
  if (!(to - from >= 86_400_000)) return 1;
  return (Date.parse(end.slice(0, 10)) - Date.parse(start.slice(0, 10))) / 86_400_000 + 1;
}

/** Tanggal "2027-02-06" tanpa pergeseran zona waktu. */
export function dayLabel(day: string, locale: string): string {
  return new Intl.DateTimeFormat(locale, { weekday: "short", day: "numeric", month: "short", timeZone: "UTC" }).format(new Date(`${day}T00:00:00Z`));
}
