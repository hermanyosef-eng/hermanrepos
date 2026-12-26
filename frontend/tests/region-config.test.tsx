import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { AuthForm } from "@/app/(site)/auth/AuthForm";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { BankAccounts } from "@/components/BankAccounts";
import { ContactVerification } from "@/components/ContactVerification";
import { FormError } from "@/components/FormError";
import { IdentityForm } from "@/components/IdentityForm";
import { ApiError, setSession } from "@/lib/api";
import { DEFAULT_REGION, type RegionConfig } from "@/lib/region-config";
import type { Profile } from "@/lib/types";
import { customer, inLocale, REGIONS, stubApi } from "./helpers";

const ID = DEFAULT_REGION;
const { AU, JP } = REGIONS;
const categories = [{ id: "k1", name: "Studio Musik", slug: "music-studio", icon: "" }];
const show = (region: RegionConfig, ui: React.ReactElement) => renderPlain(inLocale("id", ui, region));
const options = (label: string) => within(screen.getByLabelText(label)).getAllByRole("option").map((o) => o.textContent);

/** Memuat ulang modulnya, karena jawaban backend disimpan selama proses server hidup. */
async function fresh() {
  vi.resetModules();
  return (await import("@/lib/region-config")).getRegionConfig;
}

describe("membaca GET /config/public", () => {
  test.each([
    ["ID", ID, "IDR", "+62", "id"],
    ["AU", AU, "AUD", "+61", "en"],
    ["JP", JP, "JPY", "+81", "ja"],
  ] as const)("APP_COUNTRY=%s", async (country, answer, currency, phone_prefix, default_locale) => {
    const get = await fresh();
    const request = stubApi({ "GET /config/public": answer });
    const config = await get();
    expect(config).toMatchObject({ country, currency, phone_prefix, default_locale, deployment_mode: "regional" });
    expect(config.countries.map((c) => c.code)).toEqual([country]);
    await get();
    expect(request).toHaveBeenCalledTimes(1);
  });

  test("backend mati: jawaban terakhir tetap dipakai, atau bawaannya kalau belum pernah ada", async () => {
    vi.spyOn(console, "warn").mockImplementation(() => undefined);
    const get = await fresh();
    stubApi({});
    expect(await get()).toEqual(ID);
    stubApi({ "GET /config/public": AU });
    expect((await get()).country).toBe("AU");
    vi.spyOn(Date, "now").mockReturnValue(Date.now() + 120_000);
    stubApi({});
    expect((await get()).country).toBe("AU");
  });
});

describe("formulir mengikuti negara deployment", () => {
  beforeEach(() => setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } }));

  test.each([
    [ID, "Harga per jam (Rp)", ["Provinsi", "Kabupaten / Kota", "Kecamatan", "Alamat lengkap", "Kode pos", "PO Box (opsional)", "No. Telepon Lokasi (opsional)"], ["WIB", "WITA", "WIT"]],
    [AU, "Harga per jam (A$)", ["State / Territory", "Suburb / Kota", "Alamat jalan", "Postcode", "PO Box (opsional)", "No. Telepon Lokasi (opsional)"], ["Sydney", "Melbourne", "Brisbane", "Adelaide", "Darwin", "Perth", "Hobart"]],
    [JP, "Harga per jam (¥)", ["Prefektur (都道府県)", "Kota / Distrik (市区町村)", "Jalan / Gedung", "Kode pos (〒)", "PO Box (opsional)", "No. Telepon Lokasi (opsional)"], ["JST"]],
  ])("alamat, mata uang, dan zona waktu space", async (region, price, address, zones) => {
    stubApi({ "GET /categories": categories, "GET /users/me": { registered_country: region.country } });
    show(region, <SpaceForm />);
    expect(await screen.findByLabelText(price)).toBeInTheDocument();
    const card = screen.getByRole("heading", { name: "Lokasi & alamat" }).closest("section")!;
    expect([...card.querySelectorAll("label")].map((l) => l.childNodes[0].textContent)).toEqual(address);
    expect(options("Zona waktu")).toEqual(zones);
    expect(screen.queryByLabelText("Negara")).not.toBeInTheDocument();
    expect(screen.queryByText(/Buat akun overseas/)).not.toBeInTheDocument();
  });

  test.each([
    [ID, ["KTP (NIK 16 digit)", "Paspor"]],
    [AU, ["SIM Australia", "Paspor", "Kartu Photo ID"]],
    [JP, ["My Number Card (マイナンバーカード)", "SIM Jepang (運転免許証)", "Kartu Residen / Zairyu Card (在留カード)", "Paspor"]],
  ])("dokumen KYC", (region, documents) => {
    show(region, <IdentityForm kyc={null} account={{ registered_country: null, phone: null }} onSubmitted={() => undefined} />);
    expect(options("Jenis dokumen")).toEqual(documents);
    expect(screen.queryByLabelText("Negara penerbit dokumen")).not.toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Nomor telepon" })).toHaveAttribute("placeholder", region.countries[0].phone.example);
  });

  test("pendaftaran penyedia tempat memakai negara deployment tanpa bertanya", async () => {
    const request = stubApi({ "POST /auth/register": customer });
    show(JP, <AuthForm initialMode="register" initialRole="PROVIDER" />);
    expect(screen.queryByLabelText("Negara akun")).not.toBeInTheDocument();
    fireEvent.submit(screen.getByRole("button", { name: "Buat akun" }).closest("form")!);
    await waitFor(() => expect(request).toHaveBeenCalled());
    expect(JSON.parse(String(request.mock.calls[0][1]?.body))).toMatchObject({ registered_country: "JP" });
  });

  test("daftar bank diminta untuk negara akun, dan rekening yang belum dikonfirmasi diberi tanda", async () => {
    const request = stubApi({ "GET /banks": [{ code: "AU_CBA", name: "Commonwealth Bank" }] });
    const { unmount } = show(AU, <BankAccounts country="AU" accounts={[]} onChanged={async () => undefined} />);
    expect(await screen.findByRole("option", { name: "Commonwealth Bank" })).toBeInTheDocument();
    expect(request.mock.calls[0][0]).toMatch(/\/banks\?country=AU$/);
    expect(screen.getByText("BSB dan nomor rekening digabung, 11 sampai 16 digit")).toBeInTheDocument();
    unmount();
    const account = { id: "b1", bank_name: "Commonwealth Bank", account_number: "••••5678", account_holder_name: "Sam Lee", is_primary: true };
    show(AU, <BankAccounts country="AU" accounts={[{ ...account, is_verified: false }, { ...account, id: "b2", is_verified: true }]} onChanged={async () => undefined} />);
    expect(screen.getAllByText("Belum dikonfirmasi bank")).toHaveLength(1);
  });

  test("label nomor telepon mengikuti jalur kodenya", () => {
    const profile = { email: "a@test.local", phone: "+61412345678", registered_country: "AU", is_verified: true, phone_verified: false } as Profile;
    const { unmount } = show(AU, <ContactVerification profile={profile} countryLocked={false} onChanged={() => undefined} />);
    expect(screen.getByText("Nomor WhatsApp")).toBeInTheDocument();
    unmount();
    show({ ...AU, phone_otp_channel: "sms" }, <ContactVerification profile={profile} countryLocked={false} onChanged={() => undefined} />);
    expect(screen.getByText("Nomor telepon")).toBeInTheDocument();
  });
});

test("kode negara di pesan backend tampil sebagai nama negara", () => {
  const { unmount } = show(AU, <FormError error={new ApiError("Data tidak valid", 422, ["Negara akun harus AU", "Nomor rekening harus 11 sampai 16 digit"], "VALIDATION")} />);
  expect(screen.getByText("Negara akun harus Australia")).toBeInTheDocument();
  expect(screen.getByText("Nomor rekening harus 11 sampai 16 digit")).toBeInTheDocument();
  unmount();
  renderPlain(inLocale("en", <FormError error={new ApiError("Data tidak valid", 422, ["Negara dokumen harus ID, AU, JP"], "VALIDATION")} />));
  expect(screen.getByText("The document must be from Indonesia, Australia, or Japan")).toBeInTheDocument();
});
