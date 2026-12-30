import { afterEach, expect, test, vi } from "vitest";
import { toWebp } from "@/lib/toWebp";

afterEach(() => vi.unstubAllGlobals());

const photo = new File([new Uint8Array(1000)], "studio.jpg", { type: "image/jpeg" });

function fakeCanvas(output: Blob) {
  vi.stubGlobal("createImageBitmap", async () => ({ width: 4000, height: 2000, close() {} }));
  const canvas = { width: 0, height: 0, getContext: () => ({ drawImage() {} }), toBlob: (done: (b: Blob) => void) => done(output) };
  vi.spyOn(document, "createElement").mockReturnValue(canvas as unknown as HTMLElement);
  return canvas;
}

test("foto besar dikecilkan dan disimpan sebagai WebP", async () => {
  const canvas = fakeCanvas(new Blob([new Uint8Array(100)], { type: "image/webp" }));
  const out = await toWebp(photo);
  expect([out.name, out.type, out.size]).toEqual(["studio.webp", "image/webp", 100]);
  expect([canvas.width, canvas.height]).toEqual([2048, 1024]);
});

test("file asli dipakai kalau browser tidak bisa membuat WebP", async () => {
  fakeCanvas(new Blob([new Uint8Array(100)], { type: "image/png" }));
  expect(await toWebp(photo)).toBe(photo);
  const video = new File(["x"], "v.mp4", { type: "video/mp4" });
  expect(await toWebp(video)).toBe(video);
});
