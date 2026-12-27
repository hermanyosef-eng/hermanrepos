/** Alamat publik lengkap untuk path di situs ini. */
export const siteUrl = (path: string) => new URL(path, process.env.NEXT_PUBLIC_APP_URL || "http://localhost:3000").href;
