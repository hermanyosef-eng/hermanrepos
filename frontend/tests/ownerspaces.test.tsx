import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { Component, type ReactNode } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import OwnerDashboardPage from "@/app/owner/dashboard/page";
import { OwnerShell } from "@/app/owner/OwnerShell";
import { MySpaces } from "@/app/owner/spaces/MySpaces";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { Providers } from "@/components/Providers";
import { setSession } from "@/lib/api";
import type { Media, Space } from "@/lib/types";
import { customer, jwt, render, router, space, stubApi, stubXHR } from "./helpers";

vi.mock("next/headers", () => ({ cookies: async () => ({ get: () => ({ value: jwt({ role: "spaceowner" }) }) }) }));

class Catch extends Component<{ children: ReactNode }, { message?: string }> {
  state: { message?: string } = {};
  static getDerivedStateFromError(error: Error) {
    return { message: error.message };
  }
  render() {
    return this.state.message ?? this.props.children;
  }
}

const SHELL = { "GET /notifications": { unread_count: 0, notifications: [] }, "GET /conversations": [], "GET /owner/cancellations": [] };
const media: Media[] = [
  { media_type: "VIDEO", url: "/v.mp4", sort_order: 0 },
  ...[1, 2, 3, 4, 5].map((n): Media => ({ media_type: "IMAGE", url: `/${n}.jpg`, sort_order: n })),
];
const mine: Space[] = [
  { ...space, media },
  { ...space, id: "s2", title: "Baru Daftar", is_active: false, is_available: false, approved_at: null },
  { ...space, id: "s3", title: "Diturunkan", is_active: false, is_available: false },
];
const categories = [{ id: "k0", name: "Rooftop", slug: "rooftop", icon: "" }, { id: "k1", name: "Studio Musik", slug: "music-studio", icon: "" }];

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  router.push.mockClear();
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
});

test("daftar space: kartu dengan status, tanpa formulir, dan tombol ke /owner/spaces/new", async () => {
  stubApi({ "GET /provider/spaces": mine });
  const { container } = render(<MySpaces />);
  const cards = await screen.findAllByRole("listitem");
  expect(cards).toHaveLength(3);
  expect(cards[0]).toHaveClass("glass-panel");
  expect(cards[0]).toHaveTextContent("Rp175.000");
  expect(cards[0].querySelector("img")).toHaveAttribute("src", "/1.jpg");
  expect(cards.map((c) => within(c).getByText(/^(Disetujui|Menunggu persetujuan|Tidak aktif)$/).textContent)).toEqual([
    "Disetujui", "Menunggu persetujuan", "Tidak aktif",
  ]);
  expect(within(cards[0]).getByRole("link", { name: "Edit Ruang Gema" })).toHaveAttribute("href", "/owner/spaces/s1/edit");
  expect(container.querySelector("form")).not.toBeInTheDocument();
  const cta = screen.getByRole("link", { name: "Daftarkan space" });
  expect(cta).toHaveAttribute("href", "/owner/spaces/new");
  expect(cta).toHaveClass("btn");
});

test("jeda space: status terpisah dari persetujuan admin, dan alasan admin tampil di kartunya", async () => {
  const api = stubApi({ "GET /provider/spaces": [mine[0], { ...mine[0], id: "s4", title: "Libur", is_available: false, is_paused: true }, { ...mine[2], takedown_reason: "Fotonya buram" }], "PUT /provider/spaces/s1/pause": null, "GET /owner/analytics": { spaces: [{ space_id: "s1", active_bookings: 2 }] } });
  render(<MySpaces />);
  const cards = await screen.findAllByRole("listitem");
  expect(cards[1]).toHaveTextContent("Dijeda");
  expect(within(cards[1]).getByRole("button", { name: "Buka lagi Libur" })).toBeInTheDocument();
  expect(cards[2]).toHaveTextContent("Diturunkan admin: Fotonya buram");
  expect(within(cards[2]).queryByRole("button", { name: /^(Jeda|Buka lagi)/ })).not.toBeInTheDocument();
  fireEvent.click(within(cards[0]).getByRole("button", { name: "Jeda Ruang Gema" }));
  const dialog = screen.getByRole("dialog");
  await waitFor(() => expect(dialog).toHaveTextContent("2 booking yang sudah dibayar tetap berjalan"));
  expect(api).not.toHaveBeenCalledWith(expect.stringContaining("/s1/pause"), expect.anything());
  fireEvent.click(within(dialog).getByRole("button", { name: "Jeda space" }));
  await waitFor(() => expect(api.mock.calls.filter(([url]) => url.endsWith("/provider/spaces?page=1"))).toHaveLength(2));
  expect(api).toHaveBeenCalledWith(expect.stringContaining("/s1/pause"), expect.objectContaining({ method: "PUT", body: '{"is_paused":true}' }));
});

test("jam operasional diubah lewat modal", async () => {
  const api = stubApi({ "GET /provider/spaces": mine, "PUT /provider/spaces/s1/operating-hours": null });
  render(<MySpaces />);
  fireEvent.click(await screen.findByRole("button", { name: "Jam operasional Ruang Gema" }));
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Simpan jam buka" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(api).toHaveBeenCalledWith(expect.stringContaining("/s1/operating-hours"), expect.objectContaining({ method: "PUT" }));
});

test("?tab=spaces yang lama dialihkan ke /owner/spaces", async () => {
  vi.stubEnv("AUTH_SERVICE_URL", "http://auth.test");
  vi.stubGlobal("fetch", vi.fn(async () => new Response(null, { status: 204 })));
  await expect(OwnerDashboardPage({ searchParams: Promise.resolve({ tab: "spaces" }) })).rejects.toThrow("REDIRECT /owner/spaces");
});

test("space baru: media diupload, dikirim, lalu kembali ke daftar dengan toast", async () => {
  window.history.replaceState(null, "", "/owner/spaces/new");
  const sent = stubXHR();
  URL.createObjectURL = vi.fn(() => "blob:x");
  URL.revokeObjectURL = vi.fn();
  const api = stubApi({ ...SHELL, "GET /categories": categories, "GET /users/me": { registered_country: "ID" }, "POST /provider/spaces": space });
  render(<Providers><OwnerShell><SpaceForm /></OwnerShell></Providers>);
  expect(await screen.findByRole("link", { name: "Kembali ke Spaces saya" })).toHaveAttribute("href", "/owner/spaces");
  for (const name of ["Informasi dasar", "Lokasi & alamat", "Kapasitas, harga & aturan", "Jam operasional & media"]) {
    expect((await screen.findByRole("heading", { level: 2, name })).closest("section")).toHaveClass("glass-panel");
  }
  const fill = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });
  fill("Nama space", "Ruang Baru");
  fireEvent.change(screen.getAllByLabelText("Kategori")[0], { target: { value: "k1" } });
  fill("Deskripsi", "Studio");
  fill("Provinsi", "Jawa Barat");
  fill("Kabupaten / Kota", "Kota Bandung");
  fill("Kecamatan", "Coblong");
  fill("Alamat lengkap", "Jl. Uji 2");
  fill("Kode pos", "40132");
  fill("Luas (m²)", "20");
  fill("Kapasitas (orang)", "6");
  fill("Harga per jam (Rp)", "90000");
  // Room pertama menggantikan kapasitas dan harga space.
  const add = screen.getByRole("button", { name: "Tambah room" });
  fireEvent.click(add);
  expect(screen.getAllByLabelText("Kapasitas (orang)")).toHaveLength(1);
  fill("Nama room", "Room A");
  fill("Kapasitas (orang)", "4");
  fill("Luas (m², opsional)", "12.5");
  fill("Harga per jam (Rp)", "50000");
  fireEvent.click(add);
  const second = screen.getByRole("group", { name: "Room 2" });
  fireEvent.change(within(second).getByLabelText("Nama room"), { target: { value: "Room B" } });
  fireEvent.change(within(second).getByLabelText("Kategori"), { target: { value: "music-studio" } });
  fireEvent.change(within(second).getByLabelText("Kapasitas (orang)"), { target: { value: "10" } });
  fireEvent.change(within(second).getByLabelText("Harga per jam (Rp)"), { target: { value: "90000" } });
  fireEvent.click(add);
  fireEvent.click(screen.getByRole("button", { name: "Hapus Room 3" }));
  fill("Durasi minimal (jam)", "2");
  const submit = screen.getByRole("button", { name: "Daftarkan space" });
  fireEvent.submit(submit.closest("form")!);
  expect(await screen.findByText("Pilih 1 video tour")).toBeInTheDocument();

  const pick = (label: RegExp, files: File[]) => fireEvent.change(screen.getByLabelText(label), { target: { files } });
  pick(/Pilih video tour/, [new File(["x"], "v.mp4", { type: "video/mp4" })]);
  pick(/Pilih foto ruangan/, [1, 2, 3, 4, 5].map((n) => new File(["x"], `${n}.jpg`, { type: "image/jpeg" })));
  for (let i = 0; i < 6; i++) {
    await waitFor(() => expect(sent.length).toBeGreaterThan(i));
    const isVideo = i === 0;
    sent[i].reply(201, { media_type: isVideo ? "VIDEO" : "IMAGE", url: `/up-${i}`, sort_order: 0 });
  }
  await waitFor(() => expect(screen.getByRole("button", { name: "Daftarkan space" })).toBeEnabled());
  fireEvent.submit(submit.closest("form")!);
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/owner/spaces"));
  expect(screen.getByText("Space dikirim. Tayang setelah disetujui admin.")).toBeInTheDocument();
  const post = api.mock.calls.find(([, init]) => init?.method === "POST")!;
  expect(JSON.parse(String(post[1]?.body))).toMatchObject({ title: "Ruang Baru", category_id: "k1", duration_step_hours: 1, reschedule_deadline_days: 1, cancel_free_days_before: 3, late_cancel_penalty_percent: 50, country: "ID", regency_district: "Kota Bandung", subdistrict: "Coblong", postal_code: "40132", po_box: "",
    rooms: [
      { name: "Room A", category: "rooftop", capacity: 4, area_sqm: 12.5, price_per_hour: 50000, min_duration_hours: 2, duration_step_hours: 1, buffer_minutes: 0 },
      { name: "Room B", category: "music-studio", capacity: 10, area_sqm: null, price_per_hour: 90000, min_duration_hours: 2 },
    ],
  });
});

test("edit space: terisi data lama dan dikirim dengan PUT; id orang lain memicu notFound", async () => {
  const api = stubApi({ "GET /categories": categories, "GET /users/me": { registered_country: "ID" }, "GET /provider/spaces": mine, "PUT /provider/spaces/s1": space });
  render(<SpaceForm id="s1" />);
  expect(await screen.findByLabelText("Nama space")).toHaveValue("Ruang Gema");
  expect(screen.getByLabelText("Kategori")).toHaveValue("k1");
  fireEvent.change(screen.getByLabelText("Harga per jam (Rp)"), { target: { value: "200000" } });
  fireEvent.submit(screen.getByRole("button", { name: "Simpan perubahan" }).closest("form")!);
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/owner/spaces"));
  const put = api.mock.calls.find(([, init]) => init?.method === "PUT")!;
  const body = JSON.parse(String(put[1]?.body)) as Space;
  expect(body.price_per_hour).toBe(200000);
  expect(body.media).toHaveLength(6);

  vi.spyOn(console, "error").mockImplementation(() => {});
  render(<Catch><SpaceForm id="milik-orang" /></Catch>);
  expect(await screen.findByText("NOT_FOUND")).toBeInTheDocument();
});
