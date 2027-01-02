import { describe, expect, it } from "vitest";
import { mapUrl, parsePoint, POINT_PATTERN, pointText } from "@/lib/point";

describe("koordinat titik kumpul", () => {
  it("membaca teks salinan peta", () => {
    expect(parsePoint(" -6.9147, 107.6024 ")).toEqual({ latitude: -6.9147, longitude: 107.6024 });
    expect(new RegExp(`^(?:${POINT_PATTERN})$`).test("-6.9147,107.6024")).toBe(true);
  });
  it("kosong atau rusak jadi tanpa koordinat", () => {
    for (const text of ["", "Stasiun Bandung", "-6.9,"]) expect(parsePoint(text)).toEqual({ latitude: null, longitude: null });
    expect(mapUrl({ latitude: null, longitude: null })).toBeNull();
    expect(pointText({ latitude: 0, longitude: 0 })).toBe("0, 0");
  });
});
