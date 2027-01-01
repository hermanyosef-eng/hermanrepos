import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import ExplorePage from "@/app/(site)/explore/page";
import LandingPage from "@/app/(site)/page";
import { CategoriesAdmin } from "@/app/admin/categories/CategoriesAdmin";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { RoomManager } from "@/app/owner/spaces/[id]/rooms/RoomManager";
import { CategoryPills } from "@/components/CategoryPills";
import { setSession } from "@/lib/api";
import { LOCALES } from "@/i18n/config";
import type { AdminCategory } from "@/lib/types";
import { customer, inLocale, MESSAGES, render, space } from "./helpers";

vi.mock("@/lib/visitor", () => ({ getRegion: async () => ({ country: "ID", supported: true, currency: "IDR" }), visitorApi: async () => [] }));

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
});

const category = (id: string, slug: string, name: string, patch: Partial<AdminCategory> = {}): AdminCategory => ({
  id, slug, name, icon: "music", is_highlighted: false, is_active: true, display_order: Number(id.slice(1)), ...patch,
});
const MUSIC = category("k1", "music-studio", "Studio Musik", { is_highlighted: true });
const KITCHEN = category("k2", "dapur-studio", "Dapur Studio", { icon: "chef-hat" });
const OTHER = category("k999", "other", "Lainnya", { icon: "shapes" });
const ALL = [MUSIC, KITCHEN, OTHER];
const LABELS = ["Studio Musik", "Dapur Studio", "Lainnya"];

/** GET /categories seperti di backend: ?highlighted=true menyaring. */
function stubCategories(list: AdminCategory[], own: Record<string, unknown> = {}) {
  const sent: [string, string, unknown][] = [];
  vi.stubGlobal("fetch", vi.fn(async (input: string, init?: RequestInit) => {
    const url = new URL(input);
    const path = url.pathname.replace("/api/v1", "");
    const method = init?.method ?? "GET";
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    const id = path.split("/")[3];
    if (method !== "GET") sent.push([method, path, body]);
    let data = own[`${method} ${path}`] ?? null;
    if (path === "/categories") data = list.filter((c) => c.is_active && (c.is_highlighted || url.searchParams.get("highlighted") !== "true"));
    if (path.startsWith("/admin/categories")) {
      if (method === "POST") list = [...list, category("k3", body.slug, body.name)];
      if (method === "PATCH") list = list.map((c) => (c.id === id ? { ...c, ...body } : c));
      if (method === "DELETE") list = list.filter((c) => c.id !== id);
      data = [...list].sort((a, b) => a.display_order - b.display_order);
    }
    return Response.json({ success: true, message: "OK", data, error: null });
  }));
  return sent;
}

const signIn = (role: "customer" | "co_admin" = "customer") => setSession({ ...customer, user: { ...customer.user, role, is_spaceowner: true } });
const options = () => within(screen.getByLabelText("Kategori")).getAllByRole("option").map((o) => o.textContent);
const pills = () => within(screen.getByRole("group", { name: "Kategori" })).getAllByRole("button").map((b) => b.textContent);
const OWNER_API = { "GET /users/me": { registered_country: "ID" }, "GET /provider/spaces": [space] };

describe("satu sumber: GET /categories", () => {
  beforeEach(() => signIn());

  test("formulir space menampilkan semua kategori aktif", async () => {
    stubCategories(ALL, OWNER_API);
    render(<SpaceForm />);
    await screen.findByLabelText("Kategori");
    expect(options()).toEqual(LABELS);
  });

  test("filter Explore menampilkan semua kategori aktif", async () => {
    stubCategories(ALL, { "GET /spaces": [] });
    render(await ExplorePage({ searchParams: Promise.resolve({}) }));
    expect(pills()).toEqual(["Semua", ...LABELS]);
    expect(await screen.findByText(/Belum ada|Tidak ada/)).toBeInTheDocument();
  });

  test("formulir room menampilkan semua kategori aktif", async () => {
    stubCategories(ALL, { ...OWNER_API, "GET /provider/spaces/s1/rooms": space.rooms });
    render(<RoomManager id="s1" />);
    fireEvent.click(await screen.findByRole("button", { name: "Tambah room" }));
    expect(options()).toEqual(LABELS);
  });

  test("halaman utama tidak menampilkan filter kategori", async () => {
    stubCategories(ALL, { "GET /banners/active": [], "GET /highlights": [] });
    render(await LandingPage());
    expect(screen.queryByRole("group", { name: "Kategori" })).not.toBeInTheDocument();
  });

  test("kategori yang sudah nonaktif tetap terpilih di space yang memakainya", async () => {
    stubCategories([KITCHEN, OTHER], OWNER_API);
    render(<SpaceForm id="s1" />);
    expect(await screen.findByLabelText("Kategori")).toHaveDisplayValue("Studio Musik");
    expect(options()).toEqual(["Dapur Studio", "Lainnya", "Studio Musik"]);
  });
});

test("Lainnya diterjemahkan di semua bahasa; nama yang diubah admin tampil apa adanya", () => {
  expect(new Set(LOCALES.map((l) => MESSAGES[l.code].categories.other)).size).toBe(8); // Kedua tulisan Mandarin sama-sama 其他.
  for (const { code } of LOCALES) {
    const renamed = category("k4", "podcast", "Ruang Siniar");
    const { unmount } = renderPlain(inLocale(code, <CategoryPills categories={[OTHER, renamed, category("k5", "constructor", "Tukang")]} value="" onChange={() => {}} />));
    expect(screen.getAllByRole("button").map((b) => b.textContent).slice(1)).toEqual([MESSAGES[code].categories.other, "Ruang Siniar", "Tukang"]);
    unmount();
  }
});

describe("panel admin", () => {
  const open = async () => {
    signIn("co_admin");
    const sent = stubCategories(ALL);
    render(<CategoriesAdmin />);
    await screen.findByText("Dapur Studio");
    return sent;
  };
  const names = () => screen.getAllByRole("listitem").map((li) => li.querySelector("p")?.textContent);

  test("menambah kategori: slug mengikuti nama, ikon bisa dipilih", async () => {
    const sent = await open();
    fireEvent.click(screen.getByRole("button", { name: "Tambah kategori" }));
    fireEvent.change(screen.getByLabelText("Nama"), { target: { value: "Café & Dapur Uji" } });
    expect(screen.getByLabelText("Slug (dipakai di tautan)")).toHaveValue("cafe-dapur-uji");
    fireEvent.click(screen.getByRole("radio", { name: "chef-hat" }));
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    expect(await screen.findByText("Café & Dapur Uji disimpan")).toBeInTheDocument();
    expect(sent).toEqual([["POST", "/admin/categories", { name: "Café & Dapur Uji", slug: "cafe-dapur-uji", icon: "chef-hat" }]]);
  });

  test("toggle highlight dan aktif, serta edit tanpa mengubah slug", async () => {
    const sent = await open();
    fireEvent.click(screen.getByRole("switch", { name: "Tampilkan Dapur Studio di Highlight" }));
    await waitFor(() => expect(screen.getByRole("switch", { name: "Tampilkan Dapur Studio di Highlight" })).toBeChecked());
    fireEvent.click(screen.getByRole("switch", { name: "Studio Musik aktif" }));
    await waitFor(() => expect(screen.getByRole("switch", { name: "Studio Musik aktif" })).not.toBeChecked());
    fireEvent.click(screen.getByRole("button", { name: /^Edit Dapur Studio|^Ubah Dapur Studio/ }));
    expect(screen.getByLabelText("Slug (dipakai di tautan)")).toHaveAttribute("readonly");
    fireEvent.change(screen.getByLabelText("Nama"), { target: { value: "Dapur" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    await screen.findByText("Dapur disimpan");
    expect(sent).toEqual([
      ["PATCH", "/admin/categories/k2", { is_highlighted: true }],
      ["PATCH", "/admin/categories/k1", { is_active: false }],
      ["PATCH", "/admin/categories/k2", { name: "Dapur", icon: "chef-hat" }],
    ]);
  });

  test("urutan bisa ditukar, dan Lainnya terkunci di akhir", async () => {
    const sent = await open();
    const last = screen.getAllByRole("listitem").at(-1)!;
    expect(within(last).queryByRole("button", { name: /Naikkan|Turunkan|Hapus/ })).toBeNull();
    expect(within(last).getByRole("switch", { name: "Lainnya aktif" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Turunkan Dapur Studio" })).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: "Naikkan Dapur Studio" }));
    await waitFor(() => expect(names()).toEqual(["Dapur Studio", "Studio Musik", "Lainnya"]));
    expect(sent.map(([, path, body]) => [path, body])).toEqual([
      ["/admin/categories/k2", { display_order: 1 }],
      ["/admin/categories/k1", { display_order: 2 }],
    ]);
  });

  test("menghapus lewat konfirmasi", async () => {
    const sent = await open();
    fireEvent.click(screen.getByRole("button", { name: "Hapus Dapur Studio" }));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Hapus" }));
    await waitFor(() => expect(names()).toEqual(["Studio Musik", "Lainnya"]));
    expect(sent).toEqual([["DELETE", "/admin/categories/k2", undefined]]);
  });
});
