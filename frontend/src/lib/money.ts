/** Angkanya dipakai apa adanya sesuai mata uang space, tidak pernah dikonversi. */
export const SYMBOL = { IDR: "Rp", AUD: "A$", JPY: "¥" } as const;
export type Currency = keyof typeof SYMBOL;
