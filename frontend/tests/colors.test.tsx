import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { CategoryPills } from "@/components/CategoryPills";
import { SpaceTile } from "@/components/SpaceTile";
import { categoryStyle } from "@/lib/categories";
import seed from "../../docs/seed/seed_data.json";
import { render, space } from "./helpers";

test("setiap kategori punya warna sendiri", () => {
  const slugs = ["music-studio", "photo-studio", "podcast", "meeting-room", "stage-performance", "dance-studio", "workshop-space", "rooftop"];
  expect(new Set(slugs.map((s) => categoryStyle(s).solid)).size).toBe(slugs.length);
  const fallback = categoryStyle("belum-ada");
  for (const s of seed.spaces) expect(categoryStyle(s.category_slug), s.category_slug).not.toBe(fallback);
});

test("chip aktif memakai warna kategorinya, Semua memakai warna brand", () => {
  const categories = [{ id: "1", name: "Studio Musik", slug: "music-studio", icon: "music" }];
  const { rerender } = render(<CategoryPills categories={categories} value="music-studio" onChange={() => {}} />);
  expect(screen.getByRole("button", { name: "Studio Musik", pressed: true })).toHaveClass("bg-[#CCFF00]");
  rerender(<CategoryPills categories={categories} value="" onChange={() => {}} />);
  expect(screen.getByRole("button", { name: "Semua", pressed: true })).toHaveClass("bg-brand");
});

test("tile besar menampilkan badge kategori, tile kecil memakai tint tanpa badge", () => {
  const { rerender } = render(<SpaceTile space={space} />);
  expect(screen.getByText("Studio Musik")).toHaveClass("bg-[#CCFF00]");
  rerender(<SpaceTile space={space} small />);
  expect(screen.queryByText("Studio Musik")).not.toBeInTheDocument();
  expect(screen.getByText("Ruang Gema").parentElement).toHaveClass("bg-lime-100/90");
});
