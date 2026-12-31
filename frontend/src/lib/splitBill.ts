/** Membagi total (satuan bulat) rata; sisa pembagian dibebankan satu-satu ke orang pertama. */
export function splitEvenly(total: number, people: number): number[] {
  const base = Math.floor(total / people);
  return Array.from({ length: people }, (_, i) => base + (i < total - base * people ? 1 : 0));
}
