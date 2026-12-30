/** Kunci satu permintaan booking. crypto.randomUUID tidak dipakai karena hanya ada di halaman https. */
export const newKey = () => crypto.getRandomValues(new Uint32Array(4)).join("-");
