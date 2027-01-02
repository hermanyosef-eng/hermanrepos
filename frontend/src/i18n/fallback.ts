type Tree = { [key: string]: string | Tree };

/** Mengisi teks yang belum diterjemahkan dengan bahasa Inggris. Pengaman saja: tes mewajibkan semua bahasa lengkap. */
export function withEnglish<T extends object>(english: T, texts: object): T {
  const merge = (base: Tree, over: Tree): Tree =>
    Object.fromEntries(
      Object.entries({ ...base, ...over }).map(([key, value]) => {
        const fallback = base[key];
        return [key, typeof value === "object" && typeof fallback === "object" ? merge(fallback, value) : value];
      }),
    );
  return merge(english as Tree, texts as Tree) as T;
}
