import { fireEvent, screen, within } from "@testing-library/react";
import { beforeEach, expect, test } from "vitest";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { setSession } from "@/lib/api";
import { AU_STATES, fullAddress } from "@/lib/address";
import { zonesOf } from "@/lib/hours";
import type { Country } from "@/lib/address";
import { customer, render, space, stubApi } from "./helpers";

const categories = [{ id: "k1", name: "Studio Musik", slug: "music-studio", icon: "" }];

const account = (registered_country: Country | null) =>
  stubApi({ "GET /categories": categories, "GET /provider/spaces": [space], "GET /users/me": { registered_country } });
beforeEach(() => setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } }));

/** Label dan isi field alamat, dari Negara sampai sebelum koordinat. */
function labels() {
  const card = screen.getByRole("heading", { name: "Lokasi & alamat" }).closest("section")!;
  return [...card.querySelectorAll("label")].map((l) => l.childNodes[0].textContent).slice(1, -3);
}
/** Formulir untuk akun yang terdaftar di satu negara. */
async function open(country: Country) {
  account(country);
  const view = render(<SpaceForm />);
  const select = await screen.findByLabelText("Negara");
  expect(select).toHaveValue(country);
  expect(select).toBeDisabled();
  expect(screen.getByText(`Terkunci ke negara akun Anda (${country}). Ingin mendaftarkan space di negara lain? Buat akun overseas baru.`)).toBeInTheDocument();
  return view;
}
const zones = () => within(screen.getByLabelText("Zona waktu")).getAllByRole("option").map((o) => o.textContent);

test("negara terkunci ke negara akun dan field alamatnya mengikuti: ID, AU, lalu JP", async () => {
  let view = await open("ID");
  expect(within(screen.getByLabelText("Negara")).getAllByRole("option").map((o) => o.textContent)).toEqual(["Indonesia", "Australia", "Jepang"]);
  expect(labels()).toEqual(["Provinsi", "Kabupaten / Kota", "Kecamatan", "Alamat lengkap", "Kode pos", "PO Box (opsional)"]);
  expect(screen.getByLabelText("Kecamatan")).toBeRequired();
  expect(screen.getByLabelText("PO Box (opsional)")).not.toBeRequired();
  expect(zones()).toEqual(["WIB", "WITA", "WIT"]);
  fireEvent.change(screen.getByLabelText("Kode pos"), { target: { value: "40132" } });

  expect(screen.getByLabelText("Harga per jam (Rp)")).toBeInTheDocument();
  fireEvent.change(screen.getByLabelText("Provinsi"), { target: { value: "Bali" } });
  expect(screen.getByLabelText("Zona waktu")).toHaveValue("Asia/Makassar");
  expect(screen.getByText(/^Waktu setempat sekarang: .* WITA$/)).toBeInTheDocument();

  view.unmount();
  view = await open("AU");
  expect(screen.getByLabelText("Zona waktu")).toHaveValue("Australia/Sydney");
  expect(screen.getByLabelText("Harga per jam (A$)")).toBeInTheDocument();
  expect(labels()).toEqual(["State / Territory", "Suburb / Kota", "Alamat jalan", "Postcode", "PO Box (opsional)"]);
  const state = screen.getByLabelText("State / Territory");
  expect(within(state).getAllByRole("option").slice(1).map((o) => o.textContent)).toEqual(["NSW", "VIC", "QLD", "WA", "SA", "TAS", "ACT", "NT"]);
  expect(screen.getByLabelText("Postcode")).toHaveValue("");
  fireEvent.change(state, { target: { value: "WA" } });
  expect(screen.getByLabelText("Zona waktu")).toHaveValue("Australia/Perth");

  expect(screen.getByText(/^Waktu setempat sekarang: .* Perth$/)).toBeInTheDocument();

  view.unmount();
  await open("JP");
  expect(screen.getByLabelText("Harga per jam (¥)")).toBeInTheDocument();
  expect(labels()).toEqual(["Prefektur (都道府県)", "Kota / Distrik (市区町村)", "Jalan / Gedung", "Kode pos (〒)", "PO Box (opsional)"]);
  expect(screen.queryByLabelText("Kecamatan")).not.toBeInTheDocument();
  expect(zones()).toEqual(["JST"]);
});

test("akun tanpa negara diarahkan memilih negara dulu", async () => {
  account(null);
  render(<SpaceForm />);
  expect(await screen.findByRole("alert")).toHaveTextContent("Pilih negara akun");
  expect(screen.queryByLabelText("Negara")).not.toBeInTheDocument();
});

test("space lama tanpa alamat rinci tetap bisa diedit", async () => {
  account("AU");
  render(<SpaceForm id="s1" />);
  expect(await screen.findByLabelText("Negara")).toHaveValue("ID"); // Negara space-nya, bukan negara akun.
  expect(await screen.findByLabelText("Kabupaten / Kota")).toHaveValue("Jakarta");
  expect(screen.getByLabelText("Alamat lengkap")).toHaveValue("Jl. Uji 1");
  expect(screen.getByLabelText("Provinsi")).not.toBeRequired();
});

test("alamat utuh ditulis menurut kebiasaan negaranya", () => {
  expect(fullAddress(space)).toBe("Jl. Uji 1");
  expect(fullAddress({ ...space, province_state: "Jawa Barat", regency_district: "Kota Bandung", subdistrict: "Coblong", postal_code: "40132", po_box: "PO Box 12" })).toBe(
    "Jl. Uji 1, Coblong, Kota Bandung, Jawa Barat 40132, PO Box 12",
  );
  expect(fullAddress({ ...space, country: "AU", address: "1 King St", province_state: "NSW", regency_district: "Newtown", postal_code: "2042" })).toBe("1 King St, Newtown NSW 2042");
  expect(fullAddress({ ...space, country: "JP", address: "神南1-1", province_state: "東京都", regency_district: "渋谷区", postal_code: "150-0001" })).toBe("〒150-0001 東京都渋谷区 神南1-1");
  expect(Object.values(AU_STATES).every((tz) => zonesOf("AU").some((z) => z.value === tz))).toBe(true);
});
