/** Mata uang mengikuti negara space. Angkanya dipakai apa adanya, tidak pernah dikonversi. */
export const CURRENCY_OF = { ID: "IDR", AU: "AUD", JP: "JPY" } as const;
export type Currency = (typeof CURRENCY_OF)[keyof typeof CURRENCY_OF];

export const SYMBOL: Record<Currency, string> = { IDR: "Rp", AUD: "A$", JPY: "¥" };
