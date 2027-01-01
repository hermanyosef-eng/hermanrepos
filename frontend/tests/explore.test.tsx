import { act, fireEvent, screen, waitFor, within, render as renderPlain } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { ExploreClient } from "@/app/(site)/explore/ExploreClient";
import { EMPTY_FILTERS, fromParams, isFiltered, toQuery, type Filters } from "@/lib/exploreFilters";
import type { City, Region } from "@/lib/types";
import { inLocale, render, space, stubApi } from "./helpers";

const categories = [{ id: "1", name: "Studio Musik", slug: "music-studio", icon: "music" }];
const cities: City[] = ["Bandung", "Jakarta", "Surabaya"].map((name) => ({ name, country: "ID" }));

const region: Region = { country: "ID", supported: true, currency: "IDR" };

type Request = ReturnType<typeof stubApi>;
const queries = (request: Request) => request.mock.calls.map(([url]) => new URL(url).search);

/** Durasi, kapasitas, dan harga ada di balik tombol Filter. */
const openFilters = () => fireEvent.click(screen.getByRole("button", { name: /^Filter/ }));

function show(initial: Partial<Filters> = {}, spaces: unknown[] = [space]) {
  const request = stubApi({ "GET /spaces": spaces });
  render(<ExploreClient region={region} categories={categories} cities={cities} initial={{ ...EMPTY_FILTERS, ...initial }} />);
  openFilters();
  return request;
}

beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: true }));
afterEach(() => vi.useRealTimers());
/** Menunggu lebih lama dari jeda ketikan. */
const settle = () => act(() => vi.advanceTimersByTimeAsync(400));

/** Link kartu space saja, tanpa sub-tab Space dan Talent di atas halaman. */
const spaceCards = () => screen.getAllByRole("link").filter((l) => l.getAttribute("href")?.startsWith("/spaces/"));

describe("lokasi", () => {
  test("pilihannya dari API, dan memilih kota langsung memuat ulang", async () => {
    const request = show();
    await settle();
    const select = screen.getByLabelText("Lokasi");
    expect(select).toHaveDisplayValue("Semua Lokasi");
    expect(within(select).getAllByRole("option").map((o) => o.textContent)).toEqual(["Semua Lokasi", ...cities.map((c) => c.name)]);

    fireEvent.change(select, { target: { value: "Bandung" } });
    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(queries(request)).toEqual(["", "?city=Bandung"]);
    expect(window.location.search).toBe("?city=Bandung");

    fireEvent.change(select, { target: { value: "" } });
    await settle();
    expect(queries(request).at(-1)).toBe("");
  });
});

test("pengunjung dari Australia melihat kota Australia dan harga dolar", async () => {
  const request = stubApi({ "GET /spaces": [{ ...space, country: "AU", currency: "AUD", price_per_hour: 90 }] });
  render(<ExploreClient region={{ country: "AU", supported: true, currency: "AUD" }} categories={categories} cities={[{ name: "Sydney", country: "AU" }]} initial={EMPTY_FILTERS} />);
  openFilters();
  await settle();
  expect(screen.getByText("AU · Australia")).toBeInTheDocument();
  expect(screen.getByText(/A\$90/)).toBeInTheDocument();
  expect(screen.getByRole("textbox", { name: "Harga terendah (A$/jam)" })).toBeInTheDocument();
  const select = screen.getByLabelText("Lokasi");
  expect(within(select).getAllByRole("option").map((o) => o.textContent)).toEqual(["Semua Lokasi", "Sydney"]);
  fireEvent.change(select, { target: { value: "Sydney" } });
  await settle();
  expect(queries(request).at(-1)).toBe("?city=Sydney");
});

describe("urutan", () => {
  test.each([
    ["Harga: Terendah ke Termahal", "price_asc"],
    ["Harga: Termahal ke Terendah", "price_desc"],
    ["Kapasitas: Paling Sedikit", "capacity_asc"],
    ["Kapasitas: Paling Banyak", "capacity_desc"],
    ["Rating Tertinggi", "rating_desc"],
  ])("%s langsung mengirim sort=%s", async (label, sort) => {
    const request = show();
    await settle();
    const select = screen.getByLabelText("Urutkan");
    expect(select).toHaveDisplayValue("Paling Relevan / Terbaru");
    fireEvent.change(select, { target: { value: within(select).getByRole<HTMLOptionElement>("option", { name: label }).value } });
    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(queries(request)).toEqual(["", `?sort=${sort}`]);
  });

  test("hasil ditampilkan sesuai urutan dari API", async () => {
    show({ sort: "price_asc" }, [
      { ...space, id: "a", slug: "murah", title: "Murah", price_per_hour: 80000 },
      { ...space, id: "b", slug: "mahal", title: "Mahal", price_per_hour: 900000 },
    ]);
    await settle();
    expect(spaceCards().map((l) => l.getAttribute("href"))).toEqual(["/spaces/murah", "/spaces/mahal"]);
  });
});

describe("rentang harga", () => {
  test("ketikan ditulis dengan pemisah ribuan dan dikirim sekali setelah jeda", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    const request = show();
    await settle();
    const min = screen.getByRole("textbox", { name: "Harga terendah (Rp/jam)" });
    await user.type(min, "150000");
    expect(min).toHaveValue("150.000");
    expect(request).toHaveBeenCalledTimes(1);
    await settle();
    expect(queries(request)).toEqual(["", "?min_price=150000"]);

    await user.type(screen.getByRole("textbox", { name: "Harga tertinggi (Rp/jam)" }), "Rp 500rb000");
    await settle();
    expect(queries(request).at(-1)).toBe("?min_price=150000&max_price=500000");

    await user.clear(min);
    await settle();
    expect(queries(request).at(-1)).toBe("?max_price=500000");
  });

  test("angka di tengah bisa diubah tanpa kursor melompat ke ujung", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    show({ min_price: 150000 });
    const min = screen.getByRole<HTMLInputElement>("textbox", { name: "Harga terendah (Rp/jam)" });
    await user.type(min, "23", { initialSelectionStart: 1, initialSelectionEnd: 1 });
    expect(min).toHaveValue("12.350.000");
    expect(min.selectionStart).toBe(4);
  });

  test("memberi tahu kalau harga tertinggi di bawah harga terendah", async () => {
    show({ min_price: 500000, max_price: 100000 }, []);
    expect(screen.getByRole("alert")).toHaveTextContent("Harga tertinggi lebih kecil dari harga terendah.");
    expect(screen.getByRole("textbox", { name: "Harga tertinggi (Rp/jam)" })).toBeInvalid();
    await settle();
  });

  const LOW = "Harga terendah (Rp/jam)";
  const HIGH = "Harga tertinggi (Rp/jam)";
  const field = (name: string) => screen.getByRole("textbox", { name });
  const thumb = (name: string) => screen.getByRole("slider", { name });
  const drag = (name: string, value: number) => fireEvent.change(thumb(name), { target: { value } });

  test("slider mengubah kedua angka, dan ujungnya berarti tidak disaring", async () => {
    const request = show();
    await settle();
    expect([thumb(LOW), thumb(HIGH)].map((x) => (x as HTMLInputElement).value)).toEqual(["0", "2000000"]);
    expect(thumb(HIGH)).toHaveAttribute("aria-valuetext", "Bebas");
    drag(LOW, 150000);
    drag(HIGH, 500000);
    expect(field(LOW)).toHaveValue("150.000");
    expect(field(HIGH)).toHaveValue("500.000");
    expect(thumb(HIGH)).toHaveAttribute("aria-valuetext", "Rp500.000");
    await settle();
    expect(queries(request)).toEqual(["", "?min_price=150000&max_price=500000"]);
    drag(LOW, 0);
    drag(HIGH, 2000000);
    expect(field(HIGH)).toHaveValue("");
    await settle();
    expect(queries(request).at(-1)).toBe("");
  });

  test("angka yang diketik menggeser slider", () => {
    show();
    fireEvent.change(field(LOW), { target: { value: "300000" } });
    fireEvent.change(field(HIGH), { target: { value: "750000" } });
    expect(thumb(LOW)).toHaveValue("300000");
    expect(thumb(HIGH)).toHaveValue("750000");
  });

  test("klik di garis memindahkan thumb terdekat", () => {
    show({ min_price: 200000, max_price: 1000000 });
    const track = thumb(LOW).parentElement!;
    track.getBoundingClientRect = () => ({ left: 0, width: 420 }) as DOMRect; // 400px untuk Rp2.000.000
    fireEvent.click(track, { clientX: 10 + 80 });
    expect(field(LOW)).toHaveValue("400.000");
    fireEvent.click(track, { clientX: 10 + 300 });
    expect(field(HIGH)).toHaveValue("1.500.000");
  });

  test("thumb tidak bisa saling melewati", () => {
    show({ min_price: 200000, max_price: 500000 });
    drag(LOW, 900000);
    expect(field(LOW)).toHaveValue("500.000");
    drag(LOW, 200000);
    drag(HIGH, 50000);
    expect(field(HIGH)).toHaveValue("200.000");
  });

  test("ketikan yang melewati batas dirapikan setelah selesai", () => {
    show({ min_price: 200000 });
    fireEvent.change(field(HIGH), { target: { value: "50000" } });
    fireEvent.blur(field(HIGH));
    expect(field(HIGH)).toHaveValue("200.000");
    fireEvent.change(field(LOW), { target: { value: "900000" } });
    fireEvent.keyDown(field(LOW), { key: "Enter" });
    expect(field(LOW)).toHaveValue("200.000");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    fireEvent.change(field(HIGH), { target: { value: "2000000" } });
    fireEvent.blur(field(HIGH));
    expect(field(HIGH)).toHaveValue("");
  });

  test("Reset Filter mengembalikan angka dan slider", async () => {
    const request = show({ min_price: 200000, max_price: 500000 });
    await settle();
    fireEvent.click(screen.getByRole("button", { name: "Reset Filter" }));
    await settle();
    expect(field(LOW)).toHaveValue("");
    expect(field(HIGH)).toHaveValue("");
    expect([thumb(LOW), thumb(HIGH)].map((x) => (x as HTMLInputElement).value)).toEqual(["0", "2000000"]);
    expect(queries(request).at(-1)).toBe("");
  });
});

test("durasi minimum dipilih lewat pill", async () => {
  const request = show();
  await settle();
  const pills = within(screen.getByRole("group", { name: "Durasi minimum" }));
  expect(pills.getAllByRole("button").map((b) => b.textContent)).toEqual(["Bebas", "1 jam", "2 jam", "3 jam", "4+ jam", "8+ jam"]);
  for (const [name, value] of [["1 jam", 1], ["2 jam", 2], ["3 jam", 3], ["4+ jam", 4], ["8+ jam", 8]] as const) {
    fireEvent.click(pills.getByRole("button", { name }));
    await settle();
    expect(queries(request).at(-1)).toBe(`?min_duration=${value}`);
    expect(pills.getByRole("button", { name })).toHaveAttribute("aria-pressed", "true");
  }
  fireEvent.click(pills.getByRole("button", { name: "Bebas" }));
  await settle();
  expect(queries(request).at(-1)).toBe("");
});

test("label durasi dalam bahasa Inggris", async () => {
  stubApi({ "GET /spaces": [] });
  renderPlain(inLocale("en", <ExploreClient region={region} categories={categories} cities={cities} initial={EMPTY_FILTERS} />));
  openFilters();
  await settle();
  expect(within(screen.getByRole("group", { name: "Minimum duration" })).getAllByRole("button").map((b) => b.textContent)).toEqual(["Any", "1h", "2h", "3h", "4h+", "8h+"]);
});

describe("kapasitas minimum", () => {
  const inputs = () => [screen.getByRole("spinbutton", { name: "Kapasitas minimum" }), screen.getByRole("slider", { name: "Kapasitas minimum" })] as const;

  test("angka dan slider saling mengikuti", async () => {
    const request = show();
    await settle();
    const [number, slider] = inputs();
    expect(number).toHaveValue(null);
    expect(number).toHaveAttribute("placeholder", "Bebas");
    expect(slider).toHaveValue("0");
    expect(slider).toHaveAttribute("aria-valuetext", "Bebas");

    fireEvent.change(number, { target: { value: "25" } });
    expect(slider).toHaveValue("25");
    expect(slider).toHaveAttribute("aria-valuetext", "25 orang");
    // Geseran beruntun hanya menghasilkan satu request.
    for (const value of [30, 40]) fireEvent.change(slider, { target: { value } });
    expect(number).toHaveValue(40);
    await settle();
    expect(queries(request)).toEqual(["", "?min_capacity=40"]);
  });

  test.each(["", "0", "-5"])("isi %j berarti bebas", async (value) => {
    const request = show({ min_capacity: 20 });
    await settle();
    const [number, slider] = inputs();
    fireEvent.change(number, { target: { value } });
    expect(slider).toHaveValue("0");
    await settle();
    expect(queries(request).at(-1)).toBe("");
  });

  test("angka di atas batas menjadi 100", () => {
    show();
    const [number, slider] = inputs();
    fireEvent.change(number, { target: { value: "250" } });
    expect(number).toHaveValue(100);
    expect(slider).toHaveValue("100");
  });

  test("Reset Filter mengosongkan durasi dan kapasitas", async () => {
    const request = show({ min_duration: 4, min_capacity: 20 });
    await settle();
    fireEvent.click(screen.getByRole("button", { name: "Reset Filter" }));
    await settle();
    const [number, slider] = inputs();
    expect(number).toHaveValue(null);
    expect(slider).toHaveValue("0");
    expect(within(screen.getByRole("group", { name: "Durasi minimum" })).getByRole("button", { name: "Bebas" })).toHaveAttribute("aria-pressed", "true");
    expect(queries(request).at(-1)).toBe("");
  });
});

describe("rating", () => {
  test("kartu menampilkan bintang dan jumlah ulasan, atau Baru kalau belum diulas", async () => {
    show({}, [
      { ...space, id: "a", slug: "a", avg_rating: 4.8, review_count: 12 },
      { ...space, id: "b", slug: "b", avg_rating: 5, review_count: 1 },
      { ...space, id: "c", slug: "c", avg_rating: 0, review_count: 0 },
    ]);
    await settle();
    const [rated, perfect, fresh] = spaceCards();
    expect(within(rated).getByText("4,8 (12)")).toBeInTheDocument();
    expect(rated.querySelector(".lucide-star")).toHaveClass("fill-amber-400");
    expect(rated).toHaveAccessibleName(/Rating 4,8 dari 5, 12 ulasan/);
    expect(within(rated).queryByText("Baru")).not.toBeInTheDocument();
    expect(within(perfect).getByText("5,0 (1)")).toBeInTheDocument();
    expect(within(fresh).getByText("Baru")).toBeInTheDocument();
    expect(fresh).toHaveAccessibleName(/Belum ada ulasan/);
    expect(fresh.querySelector(".lucide-star")).toBeNull();
    expect(fresh).not.toHaveTextContent(/0,0|\(0\)/);
  });

  test("tidak ada filter rating, dan link lama dengan min_rating tidak menyaring", async () => {
    const request = show(fromParams({ min_rating: "4" }, cities));
    await settle();
    expect(screen.queryByText(/rating minimum/i)).not.toBeInTheDocument();
    expect(queries(request)).toEqual([""]);
  });
});

test("Reset Filter hanya aktif kalau ada yang diubah, dan mengembalikan semuanya", async () => {
  const request = show();
  await settle();
  expect(screen.getByRole("status")).toHaveTextContent("Menampilkan 1 ruang");
  const reset = screen.getByRole("button", { name: "Reset Filter" });
  expect(reset).toBeDisabled();

  fireEvent.change(screen.getByLabelText("Kata kunci"), { target: { value: "drum" } });
  fireEvent.click(screen.getByRole("button", { name: "Studio Musik" }));
  await settle();
  expect(queries(request).at(-1)).toBe("?q=drum&category=music-studio");
  expect(reset).toBeEnabled();

  fireEvent.click(reset);
  await settle();
  expect(queries(request).at(-1)).toBe("");
  expect(screen.getByLabelText("Kata kunci")).toHaveValue("");
  expect(window.location.search).toBe("");
  expect(reset).toBeDisabled();
});

test("jawaban lama tidak menimpa hasil filter yang lebih baru", async () => {
  const pending: ((title: string) => void)[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(() => new Promise((resolve) => pending.push((title) => resolve(Response.json({ success: true, message: "OK", data: [{ ...space, title }], error: null }))))),
  );
  render(<ExploreClient region={region} categories={categories} cities={cities} initial={EMPTY_FILTERS} />);
  await settle();
  fireEvent.change(screen.getByLabelText("Lokasi"), { target: { value: "Bandung" } });
  await settle();
  pending[1]("Hasil baru");
  pending[0]("Hasil lama");
  await waitFor(() => expect(screen.getByText("Hasil baru")).toBeInTheDocument());
  expect(screen.queryByText("Hasil lama")).not.toBeInTheDocument();
});

test("alamat halaman dibaca balik, nilai aneh diabaikan", () => {
  const filters: Filters = { q: "drum", category: "music-studio", city: "Bandung", min_price: 100000, max_price: 250000, min_duration: 2, min_capacity: 5, sort: "price_desc" };
  expect(fromParams(Object.fromEntries(toQuery(filters)), cities)).toEqual(filters);
  expect(fromParams({ city: "bandung" }, cities).city).toBe("Bandung");
  expect(fromParams({ city: "Atlantis", sort: "acak", min_price: "-1", max_price: "abc", min_duration: "99", q: ["a", "b"] }, cities)).toEqual({ ...EMPTY_FILTERS, min_duration: 8 });
  expect(fromParams({ min_duration: "6", min_capacity: "150" }, cities)).toEqual({ ...EMPTY_FILTERS, min_duration: 4, min_capacity: 100 });
  expect(fromParams({ min_price: "500000", max_price: "100000" }, cities)).toEqual({ ...EMPTY_FILTERS, min_price: 100000, max_price: 500000 });
  expect(fromParams({ country: "AU" }, cities)).toEqual(EMPTY_FILTERS);
  expect(isFiltered(EMPTY_FILTERS)).toBe(false);
  expect(isFiltered({ ...EMPTY_FILTERS, sort: "price_asc" })).toBe(true);
});

test("Muat lagi menambah halaman berikutnya tanpa kembar, lalu hilang", async () => {
  const pages: Record<string, unknown[]> = { "1": [{ ...space, id: "a", title: "Satu" }, { ...space, id: "b", title: "Dua" }], "2": [{ ...space, id: "b", title: "Dua" }, { ...space, id: "c", title: "Tiga" }] };
  const request = vi.fn(async (input: string) =>
    Response.json({ success: true, message: "OK", data: pages[new URL(input).searchParams.get("page") ?? "1"], error: null }, { headers: { "X-Total-Count": "3" } }),
  );
  show({ q: "studio" });
  vi.stubGlobal("fetch", request);
  await settle();
  expect(screen.getByRole("status")).toHaveTextContent("Menampilkan 2 dari 3 ruang");
  fireEvent.click(screen.getByRole("button", { name: "Muat lagi" }));
  await settle();
  expect(request.mock.calls.at(-1)![0]).toMatch(/\/spaces\?q=studio&page=2$/);
  expect(screen.getByRole("status")).toHaveTextContent("Menampilkan 3 ruang");
  expect(screen.queryByRole("button", { name: "Muat lagi" })).not.toBeInTheDocument();
});

test("tombol Filter menunjukkan jumlah filter yang tersembunyi", async () => {
  show({ min_capacity: 5, max_price: 100000 });
  await settle();
  const button = screen.getByRole("button", { name: /^Filter/ });
  expect(button).toHaveTextContent("Filter2");
  fireEvent.click(button);
  expect(screen.queryByRole("slider", { name: "Kapasitas minimum" })).not.toBeInTheDocument();
});
