import { fireEvent, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { AuthForm } from "@/app/(site)/auth/AuthForm";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { getSession, setSession } from "@/lib/api";
import type { Profile, Role } from "@/lib/types";
import { customer, render, router, space, stubApi } from "./helpers";

vi.mock("@/app/owner/OwnerShell", () => ({ useOwner: () => ({ toast: vi.fn() }) }));

const profile: Profile = {
  id: "u1", name: "Raka Wijaya", username: null, email: "raka@test.local", location: "Bandung", phone: null, role: "customer",
  is_active: true, is_verified: true, created_at: "2026-01-01T00:00:00Z", is_spaceowner: true, display_name: null, owner_display_name: "Studio Senja", owner_contact_phone: null, owner_contact_email: null, avatar_url: null,
  phone_verified: false, profile_completed: true, has_password: false, kyc_status: "VERIFIED", password_expires_at: null, registered_country: "ID",
};
const login = (role: Role) => setSession({ ...customer, user: { ...customer.user, role, is_spaceowner: true } });
const legal = () => screen.findByLabelText(/^Nama asli/);

describe("profil", () => {
  beforeEach(() => login("customer"));

  test("KYC terverifikasi: nama asli terkunci, alias customer tetap bisa diganti", async () => {
    const api = stubApi({
      "GET /users/me": profile, "GET /users/me/balance": { balances: [], transactions: [] },
      "PATCH /users/me": { ...profile, display_name: "Raka Drum" },
    });
    render(<ProfileSettings mode="customer" />);
    expect(await legal()).toHaveAttribute("readonly");
    expect(await legal()).toHaveAccessibleDescription(/^Terkunci/);
    const alias = screen.getByLabelText("Nama alias (tampil publik)");
    expect(alias).toHaveAccessibleDescription(/^Nama ini yang terlihat di ulasan/);
    expect(screen.queryByLabelText(/^Nama Toko/)).not.toBeInTheDocument();
    fireEvent.change(alias, { target: { value: "Raka Drum" } });
    fireEvent.submit(alias.closest("form")!);
    expect(await screen.findByRole("heading", { name: "Raka Drum" })).toBeInTheDocument();
    const body = JSON.parse(String(api.mock.calls.find(([, init]) => init?.method === "PATCH")![1]?.body));
    expect(body).toMatchObject({ display_name: "Raka Drum", name: "Raka Wijaya" });
    expect(body).not.toHaveProperty("owner_display_name"); // Alias mode lain tidak ikut terhapus.
  });

  test("belum terverifikasi: nama asli masih bisa diganti di profil customer", async () => {
    stubApi({ "GET /users/me": { ...profile, kyc_status: "PENDING" }, "GET /users/me/balance": { balances: [], transactions: [] } });
    render(<ProfileSettings mode="customer" />);
    expect(await legal()).not.toHaveAttribute("readonly");
  });

  test("profil space owner hanya mengubah nama toko dan kontak brand; nama asli cuma ditampilkan", async () => {
    const api = stubApi({
      "GET /users/me": { ...profile, has_password: true }, "GET /bank-accounts/me": [],
      "PATCH /owner/profile": { ...profile, owner_display_name: "Kemang Creative Hub", owner_contact_phone: "+6281234567801", owner_contact_email: "halo@kemang.test" },
    });
    render(<ProfileSettings mode="owner" />);
    const brand = await screen.findByLabelText("Nama Toko / Brand Studio");
    expect(brand).toHaveValue("Studio Senja");
    const phone = screen.getByLabelText("No. Telepon / WhatsApp Brand");
    const email = screen.getByLabelText("Email Kontak Brand");
    expect(screen.getAllByRole("textbox")).toEqual([brand, phone, email]);
    for (const input of [phone, email]) {
      expect(input).toHaveValue(""); // Kontak pribadi tidak pernah diisikan otomatis.
      expect(input).toHaveAccessibleDescription(/^Kontak ini hanya terlihat oleh customer yang booking-nya sudah dibayar/);
    }
    expect(screen.queryByRole("heading", { name: "Ganti password" })).not.toBeInTheDocument();
    expect(screen.getAllByText(/Raka Wijaya/)).toHaveLength(1);
    expect(screen.getByText("Nama asli: Raka Wijaya")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Kelola nama asli dan alias di Profil & akun" })).toHaveAttribute("href", "/profile");

    fireEvent.change(brand, { target: { value: "Kemang Creative Hub" } });
    fireEvent.change(phone, { target: { value: "0812 3456 7801" } });
    fireEvent.change(email, { target: { value: "halo@kemang.test" } });
    fireEvent.submit(brand.closest("form")!);
    expect(await screen.findByRole("heading", { name: "Kemang Creative Hub" })).toBeInTheDocument();
    expect(screen.getByText("Profil brand disimpan.")).toBeInTheDocument();
    const body = JSON.parse(String(api.mock.calls.find(([, init]) => init?.method === "PATCH")![1]?.body));
    expect(body).toEqual({ owner_display_name: "Kemang Creative Hub", owner_contact_phone: "0812 3456 7801", owner_contact_email: "halo@kemang.test" });
    expect(screen.getByLabelText("No. Telepon / WhatsApp Brand")).toHaveValue("+6281234567801");
  });

  test.each(["customer", "admin"] as const)("alias di /profile sama untuk %s, tanpa input nama toko", async (mode) => {
    const role = mode === "admin" ? "superadmin" : "customer";
    login(role);
    const mine = { ...profile, role } as Profile;
    const api = stubApi({
      "GET /users/me": mine, "GET /users/me/balance": { balances: [], transactions: [] },
      "PATCH /users/me": { ...mine, display_name: "Kak Raka" },
    });
    render(<ProfileSettings mode={mode} />);
    expect(await legal()).toHaveValue("Raka Wijaya");
    expect(screen.queryByLabelText(/^Nama Toko/)).not.toBeInTheDocument();
    const alias = screen.getByLabelText("Nama alias (tampil publik)");
    fireEvent.change(alias, { target: { value: "Kak Raka" } });
    fireEvent.submit(alias.closest("form")!);
    expect(await screen.findByRole("heading", { name: "Kak Raka" })).toBeInTheDocument();
    expect(getSession()?.user.display_name).toBe("Kak Raka");
    const body = JSON.parse(String(api.mock.calls.find(([, init]) => init?.method === "PATCH")![1]?.body));
    expect(body).toMatchObject({ display_name: "Kak Raka", name: "Raka Wijaya" });
    expect(body).not.toHaveProperty("owner_display_name");
  });

  test("admin tanpa nama toko tampil sebagai LockinSpace Official di area space owner", async () => {
    login("superadmin");
    stubApi({ "GET /users/me": { ...profile, role: "superadmin", kyc_status: null, owner_display_name: null } });
    render(<ProfileSettings mode="owner" />);
    expect(await screen.findByRole("heading", { name: "LockinSpace Official" })).toBeInTheDocument();
    expect(screen.getByLabelText(/^Nama Toko/)).toHaveAccessibleDescription(/yang tampil LockinSpace Official/);
    expect(screen.queryByLabelText(/^Nama (asli|alias)/)).not.toBeInTheDocument();
  });
});

describe("daftar akun", () => {
  test("space owner mengisi nama asli dan nama toko; penyewa hanya nama asli", async () => {
    setSession(null);
    const api = stubApi({ "POST /auth/register": { ...customer, user: { ...customer.user, is_spaceowner: true } } });
    render(<AuthForm initialMode="register" initialRole="RENTER" />);
    const field = screen.getByLabelText(/^Nama asli/);
    expect(field).toBeRequired();
    expect(screen.queryByLabelText(/^Nama Toko/)).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("radio", { name: /Penyedia tempat/ }));
    const brand = screen.getByLabelText(/^Nama Toko/);
    expect(brand).toBeRequired();
    fireEvent.change(field, { target: { value: "Raka Pratama" } });
    fireEvent.change(brand, { target: { value: "Studio Ruang Kreatif" } });
    fireEvent.submit(field.closest("form")!);
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/owner/onboarding"));
    const body = JSON.parse(String(api.mock.calls.find(([, init]) => init?.method === "POST")![1]?.body));
    expect(body).toMatchObject({ role: "PROVIDER", full_name: "Raka Pratama", owner_display_name: "Studio Ruang Kreatif" });
  });
});

describe("nama host di formulir space", () => {
  const open = (role: Role, host_display_name = "", id?: string) => {
    login(role);
    stubApi({
      "GET /categories": [{ id: "k1", name: "Studio Musik", slug: "music-studio", icon: "" }],
      "GET /provider/spaces": [{ ...space, host_display_name }], "GET /users/me": { registered_country: "ID" },
    });
    render(<SpaceForm id={id} />);
    return screen.findByLabelText("Nama host tampil di publik");
  };

  test("admin: wajib dan sudah terisi LockinSpace Official", async () => {
    const field = await open("superadmin");
    expect(field).toBeRequired();
    expect(field).toHaveValue("LockinSpace Official");
    expect(field).toHaveAccessibleDescription(/Akun adminmu tidak pernah tampil/);
  });

  test("space owner: opsional, dan memuat isi yang tersimpan", async () => {
    const field = await open("spaceowner", "Rooftop Kemang", "s1");
    expect(field).not.toBeRequired();
    await waitFor(() => expect(field).toHaveValue("Rooftop Kemang"));
  });
});
