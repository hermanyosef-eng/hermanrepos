import Redis from "ioredis";

// Khusus server. Salinan terakhir halaman Privacy disimpan di Redis tanpa masa berlaku, supaya tetap bisa dibaca
// saat sumbernya (cms atau space-service) mati. Redis yang mati hanya berarti tidak ada salinan.
let client: Redis | null | undefined;

function redis(): Redis | null {
  if (client === undefined) {
    const url = process.env.REDIS_URL;
    client = url ? new Redis(url, { maxRetriesPerRequest: 1, connectTimeout: 1000, commandTimeout: 1000 }) : null;
    client?.on("error", () => undefined); // Kegagalannya sudah terlihat di hasil perintah.
  }
  return client;
}

export async function keep(key: string, value: unknown): Promise<void> {
  try {
    await redis()?.set(`page:${key}`, JSON.stringify(value));
  } catch (err) {
    console.warn("Salinan halaman tidak bisa disimpan:", err instanceof Error ? err.message : err);
  }
}

export async function kept<T>(key: string): Promise<T | null> {
  try {
    const raw = await redis()?.get(`page:${key}`);
    return raw ? (JSON.parse(raw) as T) : null;
  } catch (err) {
    console.warn("Salinan halaman tidak bisa dibaca:", err instanceof Error ? err.message : err);
    return null;
  }
}
