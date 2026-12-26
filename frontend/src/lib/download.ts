import { ApiError, baseURL, unwrap } from "./api";

/** Mengunduh file yang butuh login. Lewat fetch, supaya penolakan tampil sebagai pesan dan bukan halaman JSON. */
export async function download(path: string, filename: string): Promise<void> {
  let res: Response;
  try {
    res = await fetch(baseURL + path, { credentials: "include", cache: "no-store" });
  } catch {
    throw new ApiError("Server tidak bisa dihubungi.", 0, [], "NETWORK");
  }
  if (!res.ok) unwrap(res.status, await res.json().catch(() => null));
  const url = URL.createObjectURL(await res.blob());
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 10_000); // Safari masih membacanya setelah klik.
}
