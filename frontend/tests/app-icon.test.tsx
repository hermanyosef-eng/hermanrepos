import { readFileSync } from "node:fs";
import { expect, test } from "vitest";

test("icon.svg berupa SVG 32x32 tanpa script", () => {
  const svg = readFileSync("src/app/icon.svg", "utf8");
  const root = new DOMParser().parseFromString(svg, "image/svg+xml").documentElement;
  expect(root.tagName).toBe("svg");
  expect([root.getAttribute("width"), root.getAttribute("height"), root.getAttribute("viewBox")]).toEqual(["32", "32", "0 0 32 32"]);
  expect(root.querySelector("script")).toBeNull();
});

test("apple-icon.png berukuran 180x180 tanpa transparansi", () => {
  const png = readFileSync("src/app/apple-icon.png");
  expect(png.subarray(1, 4).toString()).toBe("PNG");
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([180, 180]);
  expect(png[25]).toBe(2); // RGB; bagian transparan menjadi hitam di Home Screen iOS
});

test("metadata layout tidak menimpa ikon dari file", () => {
  expect(readFileSync("src/app/layout.tsx", "utf8")).not.toMatch(/\bicons\s*:/);
});
