import { fireEvent, screen, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { SpaceGallery } from "@/app/(site)/spaces/[slug]/SpaceGallery";
import { HomeBannerCarousel } from "@/components/HomeBannerCarousel";
import { UnsavedGuard } from "@/components/UnsavedGuard";
import type { Banner, Media } from "@/lib/types";
import { render } from "./helpers";

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
});

test("galeri: penghitung mengikuti geseran", () => {
  const media: Media[] = [{ media_type: "VIDEO", url: "/v.mp4", sort_order: 0 }, ...[1, 2, 3].map((n): Media => ({ media_type: "IMAGE", url: `/${n}.jpg`, sort_order: n }))];
  render(<SpaceGallery space={{ title: "Ruang Gema", media }} />);
  const region = screen.getByRole("region", { name: "Foto dan video" });
  expect(within(region).getAllByRole("img")).toHaveLength(3);
  expect(region).toHaveTextContent("1 / 4");
  const track = region.firstElementChild!;
  Object.defineProperty(track, "clientWidth", { value: 300 });
  track.scrollLeft = 610;
  fireEvent.scroll(track);
  expect(region).toHaveTextContent("3 / 4");
});

test("banner: judulnya juga ditulis sebagai teks di ponsel", () => {
  const banner = { id: "b1", title: "Diskon akhir tahun", category: "promo", image_url: "/b.png", image_width: 1200, image_height: 400, link_url: null, open_in_new_tab: false, ends_at: null } as Banner;
  render(<HomeBannerCarousel banners={[banner]} />);
  expect(screen.getByRole("img", { name: "Diskon akhir tahun" })).toHaveClass("aspect-[3/1]");
  expect(screen.getByText("Diskon akhir tahun")).toHaveClass("sm:hidden");
});

test("isian belum disimpan: link di halaman dan menutup tab ditahan dulu", () => {
  const page = (dirty: boolean) => (
    <>
      <a href="/owner/finance">Keuangan</a>
      <UnsavedGuard dirty={dirty} note="Isian hilang" />
    </>
  );
  const { rerender } = render(page(false));
  const close = () => !window.dispatchEvent(new Event("beforeunload", { cancelable: true }));
  expect(close()).toBe(false);
  rerender(page(true));
  expect(close()).toBe(true);
  expect(fireEvent.click(screen.getByRole("link"))).toBe(false);
  expect(screen.getByRole("dialog")).toHaveTextContent("Isian hilang");
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Kembali mengedit" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});
