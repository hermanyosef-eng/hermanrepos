import { describe, expect, it } from "vitest";
import { splitEvenly } from "@/lib/splitBill";

describe("splitEvenly", () => {
  it("jumlah semua bagian sama dengan total", () => {
    for (const [total, people] of [[100000, 3], [449000, 7], [5, 8]]) {
      const shares = splitEvenly(total, people);
      expect(shares).toHaveLength(people);
      expect(shares.reduce((a, b) => a + b, 0)).toBe(total);
      expect(Math.max(...shares) - Math.min(...shares)).toBeLessThanOrEqual(1);
    }
  });
});
