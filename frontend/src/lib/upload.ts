import { ApiError, baseURL, unwrap } from "./api";

export const MB = 1024 * 1024;

interface Options {
  file: File;
  /** Byte file yang sudah terkirim, tanpa pembungkus multipart. */
  onProgress: (loaded: number) => void;
  signal?: AbortSignal;
}

/** Mengirim satu file lewat XMLHttpRequest, karena fetch tidak melaporkan progress upload. */
export function upload<T>(path: string, { file, onProgress, signal }: Options): Promise<T> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", baseURL + path);
    xhr.withCredentials = true; // Cookie login HttpOnly
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * file.size));
    };
    xhr.upload.onload = () => onProgress(file.size);
    xhr.onload = () => {
      try {
        resolve(unwrap<T>(xhr.status, parse(xhr.responseText)));
      } catch (err) {
        reject(err);
      }
    };
    xhr.onerror = () => reject(new ApiError("Server tidak bisa dihubungi.", 0, [], "NETWORK"));
    xhr.onabort = () => reject(new DOMException("Upload dibatalkan", "AbortError"));
    signal?.addEventListener("abort", () => xhr.abort(), { once: true });
    const body = new FormData();
    body.append("file", file);
    xhr.send(body);
  });
}

function parse(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

/** Pemeriksaan sebelum file dikirim. Batasnya sama dengan space-service, yang tetap memeriksa isi filenya. */
export function checkMedia(file: File, kind: "image" | "video"): ApiError | null {
  const types = kind === "image" ? ["image/jpeg", "image/png", "image/webp"] : ["video/mp4", "video/webm"];
  if (!types.includes(file.type)) return new ApiError("", 415, [], "UNSUPPORTED_TYPE");
  if (file.size > (kind === "image" ? 10 : 100) * MB) return new ApiError("", 413, [], "FILE_TOO_LARGE");
  return null;
}

/** Batas yang sama ada di models/banner.go. */
const MIN_BANNER = { width: 1200, height: 400 };

/** checkMedia untuk gambar, dengan pesan sendiri kalau tipenya salah. */
const checkImage = (typeError: string) => (file: File): ApiError | null => {
  const error = checkMedia(file, "image");
  return error?.code === "UNSUPPORTED_TYPE" ? new ApiError("", 415, [], typeError) : error;
};
export const checkBanner = checkImage("BANNER_TYPE");
export const checkFaqImage = checkImage("FAQ_IMAGE_TYPE");
export const checkReviewPhoto = checkImage("REVIEW_PHOTO_TYPE");

/** Mengukur gambar di browser sebelum dikirim, supaya admin tidak menunggu upload yang pasti ditolak. */
export async function checkBannerSize(file: File): Promise<ApiError | null> {
  const url = URL.createObjectURL(file);
  try {
    const { width, height } = await new Promise<{ width: number; height: number }>((resolve, reject) => {
      const img = new Image();
      img.onload = () => resolve({ width: img.naturalWidth, height: img.naturalHeight });
      img.onerror = reject;
      img.src = url;
    });
    return width >= MIN_BANNER.width && height >= MIN_BANNER.height ? null : new ApiError("", 400, [], "BANNER_TOO_SMALL");
  } catch {
    return new ApiError("", 415, [], "BANNER_TYPE"); // Browser tidak bisa membacanya sebagai gambar.
  } finally {
    URL.revokeObjectURL(url);
  }
}
