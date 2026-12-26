import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { LocationForm } from "@/components/LocationForm";
import { LocationMapPicker, type LocationChange, type LocationValue } from "@/components/LocationMapPicker";
import type { MapProps } from "@/components/map/types";
import { setSession } from "@/lib/api";
import type { Country } from "@/lib/address";
import { parseGoogle, parseNominatim, type GoogleComponent, type NominatimPlace } from "@/lib/geocode";
import { customer, render, space } from "./helpers";

const maps = vi.hoisted(() => ({ osm: null as MapProps | null, google: null as (MapProps & { onFail: () => void }) | null }));
vi.mock("@/components/map/OsmMap", () => ({ default: (p: MapProps) => ((maps.osm = p), (<div data-testid="osm" />)) }));
vi.mock("@/components/map/GoogleMap", () => ({ default: (p: MapProps & { onFail: () => void }) => ((maps.google = p), (<div data-testid="google" />)) }));

const place = (display_name: string, address: Record<string, string>, name = ""): NominatimPlace => ({ place_id: 1, lat: "-6.2622195", lon: "106.8158583", name, display_name, address });
// Jawaban asli Nominatim, dipendekkan.
const KEMANG = place("Jalan Kemang Raya, RW 05, Bangka, Mampang Prapatan, Jakarta Selatan, Daerah Khusus Ibukota Jakarta, 12730, Indonesia", {
  road: "Jalan Kemang Raya", city_block: "RW 05", village: "Bangka", suburb: "Mampang Prapatan", city_district: "Jakarta Selatan",
  city: "Daerah Khusus Ibukota Jakarta", "ISO3166-2-lvl4": "ID-JK", postcode: "12730", country: "Indonesia", country_code: "id",
}, "Jalan Kemang Raya");
const SINGAPORE = place("Orchard Road, Singapore", { road: "Orchard Road", country: "Singapore", country_code: "sg" });
const FILLED = { address: "Jalan Kemang Raya, Bangka", province_state: "DKI Jakarta", regency_district: "Jakarta Selatan", subdistrict: "Mampang Prapatan", postal_code: "12730" };

/** Nominatim palsu, dan API sendiri kalau diperlukan. */
function stub(answer: (url: URL) => unknown, own: Record<string, unknown> = {}) {
  const mock = vi.fn(async (input: string, init?: RequestInit) => {
    const url = new URL(input);
    if (url.host === "nominatim.openstreetmap.org") return Response.json(answer(url));
    const key = `${init?.method ?? "GET"} ${url.pathname.replace("/api/v1", "")}`;
    if (!(key in own)) throw new Error(`Request tidak terduga: ${key}`);
    return Response.json({ success: true, message: "OK", data: own[key], error: null });
  });
  vi.stubGlobal("fetch", mock);
  return mock;
}

const onChange = vi.fn<(c: LocationChange) => void>();
function Picker({ country = "ID", start = { latitude: null, longitude: null, google_maps_url: "" } }: { country?: Country; start?: LocationValue }) {
  const [value, setValue] = useState(start);
  return (
    <LocationMapPicker
      country={country}
      value={value}
      fillsAddress
      onLocationChange={(c) => {
        onChange(c);
        setValue({ latitude: c.latitude, longitude: c.longitude, google_maps_url: c.google_maps_url });
      }}
    />
  );
}
const lastChange = () => onChange.mock.lastCall?.[0];
/** Titik berbeda di setiap test, karena jawaban yang sama disimpan. */
const pick = (lat: number, lng: number) => act(async () => maps.osm!.onPick({ lat, lng }));

beforeEach(() => {
  onChange.mockClear();
  maps.osm = maps.google = null;
  vi.stubEnv("NEXT_PUBLIC_GOOGLE_MAPS_API_KEY", "");
  // Jeda antar request Nominatim tidak perlu ditunggu sungguhan.
  vi.useFakeTimers({ shouldAdvanceTime: true, advanceTimeDelta: 200 });
  return async () => {
    await vi.advanceTimersByTimeAsync(3000); // Antrean request kosong lagi untuk test berikutnya.
    vi.useRealTimers();
  };
});

describe("LocationMapPicker", () => {
  test("pin dijatuhkan: koordinat dan tautan langsung terisi, lalu alamatnya", async () => {
    const fetched = stub(() => KEMANG);
    render(<Picker />);
    await screen.findByTestId("osm");
    expect(maps.osm!.center).toEqual({ lat: -6.2088, lng: 106.8456 });
    expect(screen.getByText("Belum ada pin")).toBeVisible();
    await pick(-6.2615, 106.8106);
    const spot = { latitude: -6.2615, longitude: 106.8106, google_maps_url: "https://www.google.com/maps?q=-6.2615,106.8106" };
    expect(onChange.mock.calls[0][0]).toEqual(spot);
    await waitFor(() => expect(lastChange()).toEqual({ ...spot, ...FILLED }));
    expect(screen.getByText("-6.2615, 106.8106")).toBeVisible();
    expect(screen.getByRole("link", { name: "Buka di Google Maps" })).toHaveAttribute("href", spot.google_maps_url);
    expect(screen.getByText(/Alamat sudah terisi/)).toBeVisible();
    expect(new URL(String(fetched.mock.calls[0][0])).searchParams.get("accept-language")).toBe("id");
  });

  test("hasil pencarian yang dipilih dengan keyboard mengisi alamat; mengetik saja tidak memanggil Nominatim", async () => {
    const fetched = stub(() => [KEMANG]);
    render(<Picker />);
    const box = screen.getByRole("combobox", { name: "Cari gedung, jalan, atau kota" });
    fireEvent.change(box, { target: { value: "Kemang Raya" } });
    await act(() => vi.advanceTimersByTimeAsync(2000));
    expect(fetched).not.toHaveBeenCalled();
    fireEvent.keyDown(box, { key: "Enter" });
    expect(await screen.findByRole("option", { name: /Jalan Kemang Raya/ })).toBeVisible();
    expect(new URL(String(fetched.mock.calls[0][0])).searchParams.get("countrycodes")).toBe("id");
    fireEvent.keyDown(box, { key: "ArrowDown" });
    fireEvent.keyDown(box, { key: "Enter" });
    await waitFor(() => expect(lastChange()).toMatchObject({ latitude: -6.262219, longitude: 106.815858, ...FILLED }));
    expect(screen.queryByRole("option")).toBeNull();
  });

  test("koordinat yang ditempel di pencarian langsung menjadi pin", async () => {
    stub(() => KEMANG);
    render(<Picker />);
    fireEvent.change(screen.getByRole("combobox"), { target: { value: "-6.27, 106.82" } });
    fireEvent.click(screen.getByRole("button", { name: "Cari" }));
    await waitFor(() => expect(lastChange()).toMatchObject({ latitude: -6.27, longitude: 106.82, ...FILLED }));
  });

  test("titik di luar negara space dibatalkan", async () => {
    stub(() => SINGAPORE);
    const start = { latitude: -6.2, longitude: 106.8, google_maps_url: "https://maps.app.goo.gl/lama" };
    render(<Picker start={start} />);
    await screen.findByTestId("osm");
    await pick(1.3048, 103.8318);
    expect(await screen.findByText("Titik itu di luar Indonesia. Space milikmu harus berada di Indonesia.")).toBeVisible();
    expect(lastChange()).toEqual(start);
  });

  test("alamat gagal dimuat: pin tetap tersimpan", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")));
    render(<Picker />);
    await screen.findByTestId("osm");
    await pick(-6.3, 106.9);
    expect(await screen.findByText(/alamatnya gagal dimuat/)).toBeVisible();
    expect(lastChange()).toEqual({ latitude: -6.3, longitude: 106.9, google_maps_url: "https://www.google.com/maps?q=-6.3,106.9" });
  });

  test("Reset Pin mengembalikan titik yang tersimpan", async () => {
    stub(() => KEMANG);
    const start = { latitude: -6.2, longitude: 106.8, google_maps_url: "https://maps.app.goo.gl/lama" };
    render(<Picker start={start} />);
    await screen.findByTestId("osm");
    const reset = screen.getByRole("button", { name: "Reset pin" });
    expect(reset).toBeDisabled();
    await pick(-6.21, 106.81);
    fireEvent.click(reset);
    expect(lastChange()).toEqual(start);
  });

  test("lokasi saat ini dipakai sebagai pin, dan penolakan izin dijelaskan", async () => {
    stub(() => KEMANG);
    const getCurrentPosition = vi.fn((ok: PositionCallback) => ok({ coords: { latitude: -6.2512345678, longitude: 106.85 } } as GeolocationPosition));
    vi.stubGlobal("navigator", Object.assign(Object.create(navigator), { geolocation: { getCurrentPosition } }));
    render(<Picker />);
    const button = screen.getByRole("button", { name: "Gunakan lokasi saat ini" });
    fireEvent.click(button);
    await waitFor(() => expect(lastChange()).toMatchObject({ latitude: -6.251235, longitude: 106.85, ...FILLED }));
    getCurrentPosition.mockImplementation(((_: unknown, fail: PositionErrorCallback) => fail({ code: 1 } as GeolocationPositionError)) as never);
    fireEvent.click(button);
    expect(await screen.findByText(/Akses lokasi diblokir/)).toBeVisible();
    vi.stubGlobal("navigator", Object.getPrototypeOf(navigator));
  });

  test("dengan key memakai Google Maps, dan pindah ke OpenStreetMap kalau key ditolak", async () => {
    vi.stubEnv("NEXT_PUBLIC_GOOGLE_MAPS_API_KEY", "kunci");
    render(<Picker country="JP" />);
    await screen.findByTestId("google");
    expect(maps.google!.center).toEqual({ lat: 35.6812, lng: 139.7671 });
    act(() => maps.google!.onFail());
    expect(await screen.findByTestId("osm")).toBeInTheDocument();
  });
});

test("form space: pin mengisi semua kolom alamat dan zona waktu, dan tetap bisa diedit", async () => {
  const ubud = place("Jalan Raya Ubud, Ubud, Gianyar, Bali, 80571, Indonesia", {
    road: "Jalan Raya Ubud", suburb: "Ubud", town: "Ubud", region: "Gianyar", state: "Bali", "ISO3166-2-lvl4": "ID-BA", postcode: "80571", country: "Indonesia", country_code: "id",
  });
  stub(() => ubud, { "GET /categories": [], "GET /users/me": { registered_country: "ID" } });
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
  render(<SpaceForm />);
  await screen.findByTestId("osm");
  expect(screen.queryByLabelText("Latitude")).toBeNull();
  expect(screen.queryByLabelText(/Tautan Google Maps/)).toBeNull();
  await pick(-8.5069, 115.2625);
  await waitFor(() => expect(screen.getByLabelText("Provinsi")).toHaveValue("Bali"));
  expect(screen.getByLabelText("Kabupaten / Kota")).toHaveValue("Gianyar");
  expect(screen.getByLabelText("Kecamatan")).toHaveValue("Ubud");
  expect(screen.getByLabelText("Kode pos")).toHaveValue("80571");
  expect(screen.getByLabelText("Zona waktu")).toHaveValue("Asia/Makassar");
  const street = screen.getByLabelText("Alamat lengkap");
  expect(street).toHaveValue("Jalan Raya Ubud");
  fireEvent.change(street, { target: { value: "Jalan Raya Ubud, Lantai 2" } });
  expect(street).toHaveValue("Jalan Raya Ubud, Lantai 2");
});

test("ubah lokasi cepat hanya mengirim koordinat dan tautan", async () => {
  const saved = vi.fn(async () => undefined);
  const fetched = stub(() => KEMANG, { "PUT /provider/spaces/s1/location": null });
  render(<LocationForm space={space} path="/provider/spaces/s1/location" onSaved={saved} />);
  await screen.findByTestId("osm");
  await pick(-6.28, 106.83);
  fireEvent.click(screen.getByRole("button", { name: "Simpan lokasi" }));
  await waitFor(() => expect(saved).toHaveBeenCalled());
  const put = fetched.mock.calls.find(([, init]) => init?.method === "PUT")!;
  expect(JSON.parse(String(put[1]!.body))).toEqual({ latitude: -6.28, longitude: 106.83, google_maps_url: "https://www.google.com/maps?q=-6.28,106.83" });
});

describe("hasil geocoding", () => {
  const id = { country: "Indonesia", country_code: "id" };
  test.each([
    // Kecamatan (Kebayoran Baru) hanya ada di display_name.
    ["Jakarta", place("RW 06, Cipete Utara, Kebayoran Baru, Jakarta Selatan, Daerah Khusus Ibukota Jakarta, 12730, Indonesia", { ...id, city_block: "RW 06", village: "Cipete Utara", city_district: "Jakarta Selatan", city: "Daerah Khusus Ibukota Jakarta", "ISO3166-2-lvl4": "ID-JK", postcode: "12730" }),
      ["Cipete Utara", "DKI Jakarta", "Jakarta Selatan", "Kebayoran Baru", "12730"]],
    ["Bandung", place("Museum Gedung Sate, 22, Jalan Diponegoro, Citarum, Bandung Wetan, Kota Bandung, Jawa Barat, 40122, Indonesia", { ...id, tourism: "Museum Gedung Sate", house_number: "22", road: "Jalan Diponegoro", suburb: "Citarum", district: "Bandung Wetan", city: "Kota Bandung", state: "Jawa Barat", postcode: "40122" }, "Museum Gedung Sate"),
      ["Jalan Diponegoro No. 22, Citarum", "Jawa Barat", "Kota Bandung", "Bandung Wetan", "40122"]],
    ["Sleman", place("Jalan Seturan, Janti, Catur Tunggal, Depok, Sleman, Daerah Istimewa Yogyakarta, 55821, Indonesia", { ...id, road: "Jalan Seturan", hamlet: "Janti", city_district: "Catur Tunggal", village: "Depok", county: "Sleman", state: "Daerah Istimewa Yogyakarta", postcode: "55821" }),
      ["Jalan Seturan, Catur Tunggal", "Daerah Istimewa Yogyakarta", "Sleman", "Depok", "55821"]],
    // Hanya kota: bagian yang tidak diketahui kosong, bukan tebakan.
    ["kota saja", place("Kota Bandung, Jawa Barat, Indonesia", { ...id, city: "Kota Bandung", state: "Jawa Barat" }, "Kota Bandung"), ["", "Jawa Barat", "Kota Bandung", "", ""]],
    ["Sydney", place("", { house_number: "12", road: "Bellevue Lane", suburb: "Surry Hills", city: "Sydney", state: "New South Wales", "ISO3166-2-lvl4": "AU-NSW", postcode: "2010", country_code: "au" }), ["12 Bellevue Lane", "NSW", "Surry Hills", "", "2010"]],
    ["Tokyo", place("", { road: "美竹通り", neighbourhood: "渋谷一丁目", quarter: "渋谷", city: "渋谷区", "ISO3166-2-lvl4": "JP-13", postcode: "150-0002", country_code: "jp" }), ["渋谷一丁目", "東京都", "渋谷区", "", "150-0002"]],
    ["Osaka", place("", { house_number: "20", administrative: "中之島一丁目", suburb: "北区", city: "大阪市", province: "大阪府", postcode: "530-0005", country_code: "jp" }), ["中之島一丁目20", "大阪府", "大阪市北区", "", "530-0005"]],
  ])("Nominatim: %s", (_, input, expected) => {
    const { address: a } = parseNominatim(input);
    expect([a.address, a.province_state, a.regency_district, a.subdistrict, a.postal_code]).toEqual(expected);
  });

  const parts = (list: Record<string, string>): GoogleComponent[] => Object.entries(list).map(([type, v]) => ({ long: v.split("|")[0], short: v.split("|")[1] ?? v, types: [type, "political"] }));
  test.each([
    [{ street_number: "10", route: "Jalan Kemang Raya", administrative_area_level_4: "Bangka", administrative_area_level_3: "Kecamatan Mampang Prapatan", administrative_area_level_2: "Kota Jakarta Selatan", administrative_area_level_1: "Daerah Khusus Ibukota Jakarta", country: "Indonesia|ID", postal_code: "12730" },
      ["Jalan Kemang Raya No. 10, Bangka", "DKI Jakarta", "Kota Jakarta Selatan", "Mampang Prapatan", "12730"]],
    [{ subpremise: "3", street_number: "12", route: "King Street", locality: "Newtown", administrative_area_level_1: "New South Wales|NSW", country: "Australia|AU", postal_code: "2042" }, ["3/12 King Street", "NSW", "Newtown", "", "2042"]],
    [{ premise: "1", sublocality_level_4: "２", sublocality_level_3: "１丁目", sublocality_level_2: "神南", locality: "渋谷区", administrative_area_level_1: "東京都", country: "日本|JP", postal_code: "150-0041" }, ["神南１丁目２-1", "東京都", "渋谷区", "", "150-0041"]],
  ])("Google: %#", (input, expected) => {
    const { address: a } = parseGoogle(parts(input as Record<string, string>));
    expect([a.address, a.province_state, a.regency_district, a.subdistrict, a.postal_code]).toEqual(expected);
  });
});
