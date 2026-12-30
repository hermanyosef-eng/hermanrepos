/** Sisi terpanjang foto yang disimpan. Cukup untuk layar lebar berkepadatan tinggi. */
const MAX_SIDE = 2048;

/**
 * Mengecilkan foto JPG/PNG dan menyimpannya sebagai WebP sebelum diunggah. Kalau browsernya tidak bisa membuat WebP, hasilnya
 * tidak lebih kecil, atau filenya bukan foto, file aslinya yang dikirim.
 */
export async function toWebp(file: File): Promise<File> {
  if (!/^image\/(jpeg|png)$/.test(file.type) || typeof createImageBitmap !== "function") return file;
  try {
    const bitmap = await createImageBitmap(file);
    const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    canvas.getContext("2d")?.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    bitmap.close();
    const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, "image/webp", 0.85));
    // Browser tanpa encoder WebP diam-diam mengembalikan PNG.
    if (!blob || blob.type !== "image/webp" || blob.size >= file.size) return file;
    return new File([blob], file.name.replace(/\.\w+$/, ".webp"), { type: blob.type });
  } catch {
    return file;
  }
}
