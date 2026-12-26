import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { BookingPicker } from "@/app/(site)/spaces/[slug]/BookingPicker";
import { AuthForm } from "@/app/(site)/auth/AuthForm";
import { MySpaces } from "@/app/owner/spaces/MySpaces";
import { RoomManager } from "@/app/owner/spaces/[id]/rooms/RoomManager";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { setSession } from "@/lib/api";
import { normalizePhone, phoneCountry } from "@/lib/phone";
import { countryConfig } from "@/lib/region-config";
import type { Room, Space } from "@/lib/types";
import { availability, customer, price, REGIONS, render, router, space, stubApi } from "./helpers";

const a: Room = { ...space.rooms[0], id: "ra", name: "Room A", category: "podcast", capacity: 4, price_per_hour: 50000 };
const b: Room = { ...space.rooms[0], id: "rb", name: "Room B", capacity: 12, price_per_hour: 80000, min_duration_hours: 2 };
const studio: Space = { ...space, rooms: [a, b], price_per_hour: 50000, max_capacity: 12 };
const categories = [{ id: "k1", name: "Studio Musik", slug: "music-studio", icon: "" }, { id: "k2", name: "Podcast", slug: "podcast", icon: "" }];

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  window.history.replaceState(null, "", "/");
});

describe("memilih room", () => {
  test("harga, durasi, jadwal, dan booking mengikuti room yang dipilih", async () => {
    setSession(customer);
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, search: "", assign });
    const api = stubApi({ "GET /spaces/s1/availability": availability, "POST /bookings/calculate": { ...price, subtotal_amount: 160000 }, "POST /bookings": { payment_url: "http://pay.test" } });
    render(<BookingPicker space={studio} />);
    expect(screen.getByRole("radio", { name: /^Room A/ })).toBeChecked();
    const checked = () => api.mock.calls.filter(([url]) => url.includes("/availability")).at(-1)?.[0];
    fireEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
    expect(checked()).toContain("room_id=ra");

    fireEvent.click(screen.getByRole("radio", { name: /^Room B/ }));
    expect(screen.getByLabelText("Durasi")).toHaveValue("2");
    expect(screen.getByRole("button", { name: "Pilih jam mulai" })).toBeDisabled();
    fireEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
    expect(checked()).toContain("room_id=rb");
    expect(await screen.findByText("Rp160.000")).toBeInTheDocument();
    const pay = screen.getByRole("button", { name: "Kunci slot & bayar" });
    await waitFor(() => expect(pay).toBeEnabled());
    fireEvent.click(pay);
    await waitFor(() => expect(assign).toHaveBeenCalledWith("http://pay.test"));
    expect(JSON.parse(String(api.mock.calls.at(-1)?.[1]?.body))).toMatchObject({ space_id: "s1", room_id: "rb" });
  });

  test("room tetap terpilih setelah login", async () => {
    setSession(null);
    window.history.replaceState(null, "", "/spaces/ruang-gema?room=rb");
    stubApi({ "GET /spaces/s1/availability": availability, "POST /bookings/calculate": price });
    render(<BookingPicker space={studio} />);
    expect(screen.getByRole("radio", { name: /^Room B/ })).toBeChecked();
    fireEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
    await screen.findByRole("region", { name: "Rincian harga" });
    fireEvent.click(screen.getByRole("button", { name: "Masuk & booking" }));
    expect(router.push).toHaveBeenCalledWith("/auth?next=%2Fspaces%2Fruang-gema%3Froom%3Drb");
  });

  test("space dengan satu room tidak menampilkan pilihan", async () => {
    stubApi({ "GET /spaces/s1/availability": availability });
    render(<BookingPicker space={space} />);
    await screen.findByRole("button", { name: "Mulai 09.00" });
    expect(screen.queryByRole("radio")).not.toBeInTheDocument();
  });
});

describe("kelola room", () => {
  beforeEach(() => setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } }));

  test("daftar space menampilkan jumlah room dan tombol Kelola Rooms", async () => {
    stubApi({ "GET /provider/spaces": [studio] });
    render(<MySpaces />);
    const card = await screen.findByRole("listitem");
    expect(card).toHaveTextContent("2 Rooms");
    expect(card).toHaveTextContent("Mulai Rp50.000/jam");
    expect(within(card).getByRole("link", { name: "Kelola Rooms Ruang Gema" })).toHaveAttribute("href", "/owner/spaces/s1/rooms");
  });

  test("tambah, edit, nonaktifkan, dan aktifkan lagi", async () => {
    const api = stubApi({
      "GET /categories": categories, "GET /provider/spaces": [studio], "GET /provider/spaces/s1/rooms": [a, { ...b, is_active: false }],
      "POST /spaces/s1/rooms": b, "PATCH /rooms/ra": a, "PATCH /rooms/rb": b, "DELETE /rooms/ra": a,
    });
    const sent = (method: string, path: string) => {
      const call = api.mock.calls.findLast(([url, init]) => init?.method === method && url.endsWith(path));
      return call && JSON.parse(String(call[1]?.body ?? "{}"));
    };
    render(<RoomManager id="s1" />);
    const [first, second] = await screen.findAllByRole("listitem");
    expect(first).toHaveTextContent("Aktif");
    expect(second).toHaveTextContent("Nonaktif");

    fireEvent.click(screen.getByRole("button", { name: "Tambah room" }));
    const fill = (label: string, value: string) => fireEvent.change(within(screen.getByRole("dialog")).getByLabelText(label), { target: { value } });
    fill("Nama room", "Room C");
    fill("Kategori", "podcast");
    fill("Kapasitas (orang)", "6");
    fill("Harga per jam (Rp)", "70000");
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(sent("POST", "/spaces/s1/rooms")).toEqual({
      name: "Room C", category: "podcast", area_sqm: null, capacity: 6, price_per_hour: 70000, description: "", min_duration_hours: 1, duration_step_hours: 1, buffer_minutes: 0,
    });

    fireEvent.click(screen.getByRole("button", { name: "Edit Room A" }));
    fill("Harga per jam (Rp)", "55000");
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(sent("PATCH", "/rooms/ra")).toMatchObject({ name: "Room A", price_per_hour: 55000 }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());

    fireEvent.click(screen.getByRole("button", { name: "Nonaktifkan Room A" }));
    await waitFor(() => expect(sent("DELETE", "/rooms/ra")).toBeDefined());
    fireEvent.click(screen.getByRole("button", { name: "Aktifkan Room B" }));
    await waitFor(() => expect(sent("PATCH", "/rooms/rb")).toEqual({ is_active: true }));
  });

  test("edit space dengan beberapa room: harga dan kapasitas diatur per room", async () => {
    const api = stubApi({ "GET /categories": categories, "GET /users/me": { registered_country: "ID" }, "GET /provider/spaces": [{ ...studio, media: [
      { media_type: "VIDEO", url: "/v.mp4", sort_order: 0 }, ...[1, 2, 3, 4, 5].map((n) => ({ media_type: "IMAGE" as const, url: `/${n}.jpg`, sort_order: n })),
    ] }], "PUT /provider/spaces/s1": studio });
    render(<SpaceForm id="s1" />);
    fireEvent.submit((await screen.findByRole("button", { name: "Simpan perubahan" })).closest("form")!);
    expect(screen.queryByLabelText("Harga per jam (Rp)")).not.toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Kelola Rooms" })).toHaveAttribute("href", "/owner/spaces/s1/rooms");
    await waitFor(() => expect(api.mock.calls.some(([, init]) => init?.method === "PUT")).toBe(true));
    expect(JSON.parse(String(api.mock.calls.at(-1)?.[1]?.body))).toMatchObject({ price_per_hour: 50000, max_capacity: 12, min_duration_hours: 1 });
  });
});

describe("negara akun", () => {
  test("nomor telepon dinormalkan dan harus dari negara akun", () => {
    const phone = (code: string) => countryConfig(REGIONS.global, code).phone;
    expect(normalizePhone(phone("ID"), "0812-3456 7890")).toBe("+6281234567890");
    expect(normalizePhone(phone("ID"), "62 812 3456 7890")).toBe("+6281234567890");
    expect(normalizePhone(phone("AU"), "+61 (0)412 345 678")).toBe("+61412345678");
    expect(normalizePhone(phone("JP"), "090-1234-5678")).toBe("+819012345678");
    expect(normalizePhone(phone("JP"), "+62 812 3456 7890")).toBeNull();
    expect(normalizePhone(phone("ID"), "+61412345678")).toBeNull();
    expect(normalizePhone(phone("AU"), "0412")).toBeNull();
    expect([phoneCountry(REGIONS.global.countries, "0812"), phoneCountry(REGIONS.global.countries, "+61412"), phoneCountry(REGIONS.global.countries, "+8190"), phoneCountry(REGIONS.global.countries, "+1")]).toEqual(["ID", "AU", "JP", undefined]);
  });

  test("penyedia tempat memilih negara saat mendaftar, penyewa tidak", async () => {
    const api = stubApi({ "POST /auth/register": customer });
    render(<AuthForm initialMode="register" initialRole="RENTER" />);
    expect(screen.queryByLabelText("Negara akun")).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("radio", { name: /Penyedia tempat/ }));
    fireEvent.change(screen.getByLabelText("Negara akun"), { target: { value: "AU" } });
    fireEvent.submit(screen.getByRole("button", { name: "Buat akun" }).closest("form")!);
    await waitFor(() => expect(api).toHaveBeenCalled());
    expect(JSON.parse(String(api.mock.calls[0][1]?.body))).toMatchObject({ role: "PROVIDER", registered_country: "AU" });
  });
});
