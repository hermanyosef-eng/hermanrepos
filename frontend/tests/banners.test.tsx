import { act, fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { BannersAdmin } from "@/app/admin/banners/BannersAdmin";
import { HomeBannerCarousel } from "@/components/HomeBannerCarousel";
import { setSession } from "@/lib/api";
import type { AdminBanner } from "@/lib/types";
import { customer, inLocale, render, stubApi, stubXHR } from "./helpers";

const banner = (n: number, change: Partial<AdminBanner> = {}): AdminBanner => ({
  id: `b${n}`, title: `Promo ${n}`, category: "promo", image_url: `http://api.test/media/${n}.png`, image_width: 1200, image_height: 400,
  link_url: null, open_in_new_tab: false, display_order: n - 1, is_active: true, starts_at: null, ends_at: null, ...change,
});
const three = [banner(1, { link_url: "/explore" }), banner(2), banner(3, { link_url: "https://a.test/promo", open_in_new_tab: true })];

/** Judul slide yang sedang tampil. Slide lain disembunyikan dari pembaca layar. */
const shown = () => screen.getByRole("img").getAttribute("alt");
const click = (name: string) => fireEvent.click(screen.getByRole("button", { name }));

describe("carousel", () => {
  beforeEach(() => void vi.useFakeTimers());
  afterEach(() => void vi.useRealTimers());
  const wait = (ms: number) => act(() => vi.advanceTimersByTime(ms));

  test("hanya banner ber-link yang menjadi <a>", () => {
    render(<HomeBannerCarousel banners={three} />);
    const slides = screen.getAllByRole("listitem", { hidden: true });
    expect(slides[0].querySelector("a")).toHaveAttribute("href", "/explore");
    expect(slides[0].querySelector("a")).not.toHaveAttribute("target");
    expect(slides[1].querySelector("a")).toBeNull();
    expect(slides[1].firstElementChild).toHaveClass("cursor-default");
    const outside = slides[2].querySelector("a");
    expect(outside).toHaveAttribute("target", "_blank");
    expect(outside).toHaveAttribute("rel", "noopener noreferrer");
    expect(slides.map((s) => s.hasAttribute("inert"))).toEqual([false, true, true]);
  });

  test("tombol panah dan titik mengganti slide", () => {
    render(<HomeBannerCarousel banners={three} />);
    expect(shown()).toBe("Promo 1");
    click("Banner berikutnya");
    expect(shown()).toBe("Promo 2");
    click("Banner sebelumnya");
    click("Banner sebelumnya");
    expect(shown()).toBe("Promo 3");
    click("Banner 2: Promo 2");
    expect(shown()).toBe("Promo 2");
    expect(screen.getByRole("button", { current: true })).toHaveAccessibleName("Banner 2: Promo 2");
  });

  test("bergeser sendiri tiap 5 detik, berhenti saat kursor di atasnya atau tab tidak dilihat", () => {
    render(<HomeBannerCarousel banners={three} />);
    wait(4999);
    expect(shown()).toBe("Promo 1");
    wait(1);
    expect(shown()).toBe("Promo 2");

    const carousel = screen.getByRole("region", { name: "Promo dan pengumuman" });
    fireEvent.mouseEnter(carousel);
    wait(20_000);
    expect(shown()).toBe("Promo 2");
    fireEvent.mouseLeave(carousel);
    wait(5000);
    expect(shown()).toBe("Promo 3");

    const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true);
    fireEvent(document, new Event("visibilitychange"));
    wait(20_000);
    expect(shown()).toBe("Promo 3");
    hidden.mockRestore();
    fireEvent(document, new Event("visibilitychange"));
    wait(5000);
    expect(shown()).toBe("Promo 1");
  });

  test.each([
    ["id", "Promo 2", "translateX(-100%)"],
    ["ar", "Promo 3", "translateX(200%)"],
  ] as const)("geser jari ke kiri dalam bahasa %s", (locale, title, transform) => {
    renderPlain(inLocale(locale, <HomeBannerCarousel banners={three} />));
    const carousel = screen.getByRole("region");
    const swipe = (to: number) => {
      fireEvent.touchStart(carousel, { touches: [{ clientX: 200 }] });
      fireEvent.touchEnd(carousel, { changedTouches: [{ clientX: to }] });
    };
    swipe(180); // terlalu pendek
    expect(shown()).toBe("Promo 1");
    swipe(100);
    expect(shown()).toBe(title);
    expect(screen.getByRole("list")).toHaveStyle({ transform });
  });

  test("banner kedaluwarsa hilang saat dibuka, dan yang sedang tampil hilang begitu waktunya lewat", () => {
    const ends = (ms: number) => new Date(Date.now() + ms).toISOString();
    const list = [banner(1, { ends_at: ends(-1) }), banner(2, { ends_at: ends(60_000) }), banner(3, { ends_at: ends(3000) })];
    const { container } = render(<HomeBannerCarousel banners={list} />);
    expect(screen.getAllByRole("listitem", { hidden: true })).toHaveLength(2);
    click("Banner berikutnya");
    expect(shown()).toBe("Promo 3");
    wait(3000);
    expect(shown()).toBe("Promo 2");
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    wait(57_000);
    expect(container).toBeEmptyDOMElement();
  });

  test("semua banner sudah kedaluwarsa: tidak ada sisa ruang kosong", () => {
    const { container } = render(<HomeBannerCarousel banners={three.map((b) => ({ ...b, ends_at: "2020-01-01T00:00:00Z" }))} />);
    expect(container).toBeEmptyDOMElement();
  });

  test("tanpa banner tidak ada apa-apa, satu banner tanpa kontrol", () => {
    const { container, rerender } = render(<HomeBannerCarousel banners={[]} />);
    expect(container).toBeEmptyDOMElement();
    rerender(<HomeBannerCarousel banners={[banner(1)]} />);
    expect(shown()).toBe("Promo 1");
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });
});

describe("panel admin", () => {
  let size = { width: 1200, height: 400 };
  beforeEach(() => {
    setSession({ ...customer, user: { ...customer.user, role: "co_admin" } });
    URL.createObjectURL = vi.fn(() => "blob:x");
    URL.revokeObjectURL = vi.fn();
    HTMLDialogElement.prototype.showModal = function () {
      this.open = true;
    };
    HTMLDialogElement.prototype.close = function () {
      this.open = false;
    };
    // jsdom tidak memuat gambar.
    vi.stubGlobal("Image", class {
      onload?: () => void;
      naturalWidth = size.width;
      naturalHeight = size.height;
      set src(_: string) {
        queueMicrotask(() => this.onload?.());
      }
    });
  });

  const bodies = (request: ReturnType<typeof stubApi>, method: string) =>
    request.mock.calls.filter(([, init]) => init?.method === method).map(([url, init]) => [url.split("/").at(-1), init?.body ? JSON.parse(String(init.body)) : null]);
  const list = (banners: AdminBanner[]) => ({ banners, active_count: banners.filter((b) => b.is_active).length, max_active: 5 });

  test("kuota, status klik, urutan, toggle, dan hapus", async () => {
    const request = stubApi({
      "GET /admin/banners": list([banner(1, { link_url: "/explore" }), banner(2, { is_active: false, ends_at: "2020-01-01T00:00:00Z" })]),
      "PATCH /admin/banners/b1": null, "PATCH /admin/banners/b2": null, "DELETE /admin/banners/b2": null,
    });
    render(<BannersAdmin />);
    expect(await screen.findByText("1 / 5 Banner Aktif")).toBeInTheDocument();
    const [first, second] = screen.getAllByRole("listitem");
    expect(first).toHaveTextContent("Membuka /explore");
    expect(second).toHaveTextContent("Tidak bisa diklik");
    expect(second).toHaveTextContent(/Berakhir 1 Januari 2020 .*, tidak tampil lagi/);
    expect(within(first).getByRole("button", { name: "Naikkan Promo 1" })).toBeDisabled();
    expect(within(second).getByRole("button", { name: "Turunkan Promo 2" })).toBeDisabled();

    click("Turunkan Promo 1");
    await waitFor(() => expect(bodies(request, "PATCH")).toEqual([["b2", { display_order: 0 }], ["b1", { display_order: 1 }]]));
    const toggle = screen.getByRole("switch", { name: "Tampilkan Promo 2 di halaman utama" });
    await waitFor(() => expect(toggle).toBeEnabled());
    expect(toggle).not.toBeChecked();
    fireEvent.click(toggle);
    await waitFor(() => expect(bodies(request, "PATCH").at(-1)).toEqual(["b2", { is_active: true }]));

    click("Hapus Promo 2");
    expect(bodies(request, "DELETE")).toEqual([]);
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Hapus" }));
    await waitFor(() => expect(bodies(request, "DELETE")).toEqual([["b2", null]]));
  });

  test.each([
    ["Aktif", "badge-success", {}],
    ["Aktif", "badge-success", { starts_at: "2020-01-01T00:00:00Z", ends_at: "2999-01-01T00:00:00Z" }],
    ["Terjadwal", "badge-info", { starts_at: "2999-01-01T00:00:00Z" }],
    ["Kedaluwarsa", "badge-warning", { ends_at: "2020-01-01T00:00:00Z" }],
    ["Kedaluwarsa", "badge-warning", { ends_at: "2020-01-01T00:00:00Z", is_active: false }],
    ["Nonaktif", "badge", { is_active: false }],
    ["Nonaktif", "badge", { is_active: false, starts_at: "2999-01-01T00:00:00Z" }],
  ])("badge %s (%s) untuk %o", async (label, style, change) => {
    stubApi({ "GET /admin/banners": list([banner(1, change)]) });
    render(<BannersAdmin />);
    expect(await screen.findByText(label)).toHaveClass(style);
  });

  test("gambar terlalu kecil tidak pernah dikirim, yang cukup besar bisa disimpan", async () => {
    const sent = stubXHR();
    const request = stubApi({ "GET /admin/banners": list([]), "POST /admin/banners": null });
    render(<BannersAdmin />);
    fireEvent.click(await screen.findByRole("button", { name: "Tambah banner" }));
    const form = screen.getByRole("dialog");
    expect(form).toHaveTextContent("Minimum 1200 × 400 px (JPG/PNG/WebP)");
    expect(form).toHaveTextContent("Kosongkan jika banner tidak perlu diklik");
    fireEvent.change(screen.getByLabelText(/^Judul/), { target: { value: "Promo Lebaran" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    expect(await screen.findByText("Upload gambar bannernya dulu")).toBeInTheDocument();

    const pick = (type = "image/png") => fireEvent.change(screen.getByLabelText(/gambar/i, { selector: "input[type=file]" }), { target: { files: [new File(["x"], "a.png", { type })] } });
    size = { width: 1199, height: 400 };
    pick();
    expect(await screen.findByText(/Ukuran gambar banner minimal 1200 × 400 px/)).toBeInTheDocument();
    pick("image/svg+xml");
    expect(await screen.findByText(/Gambar banner harus JPG, PNG, atau WebP/)).toBeInTheDocument();
    expect(sent).toHaveLength(0);

    size = { width: 1200, height: 400 };
    pick();
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].url).toBe("http://api.test/api/v1/admin/banners/image");
    await act(async () => sent[0].reply(201, { image_url: "http://api.test/media/a.png", image_width: 1200, image_height: 400 }));

    fireEvent.change(screen.getByLabelText(/^Mulai tampil/), { target: { value: "2030-01-07T09:00" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(bodies(request, "POST")).toEqual([["banners", {
      title: "Promo Lebaran", category: "promo", image_url: "http://api.test/media/a.png", link_url: null, open_in_new_tab: false,
      is_active: true, starts_at: new Date("2030-01-07T09:00").toISOString(), ends_at: null,
    }]]);
  });
});
