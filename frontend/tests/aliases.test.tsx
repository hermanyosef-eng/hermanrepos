import { fireEvent, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { SpaceForm } from "@/app/owner/spaces/SpaceForm";
import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { setSession } from "@/lib/api";
import type { Profile, Role } from "@/lib/types";
import { customer, render, space, stubApi } from "./helpers";

vi.mock("@/app/owner/OwnerShell", () => ({ useOwner: () => ({ toast: vi.fn() }) }));

const profile: Profile = {
  id: "u1", name: "Raka Wijaya", username: null, email: "raka@test.local", location: "Bandung", phone: null, role: "customer",
  is_active: true, is_verified: true, created_at: "2026-01-01T00:00:00Z", is_spaceowner: true, customer_display_name: null, owner_display_name: "Studio Senja", avatar_url: null,
  phone_verified: false, profile_completed: true, has_password: false, kyc_status: "VERIFIED", password_expires_at: null, registered_country: "ID",
};
const login = (role: Role) => setSession({ ...customer, user: { ...customer.user, role, is_spaceowner: true } });
const legal = () => screen.findByLabelText(/^Nama asli/);

describe("profil", () => {
  beforeEach(() => login("customer"));

  test("KYC terverifikasi: nama asli terkunci, alias customer tetap bisa diganti", async () => {
    const api = stubApi({
      "GET /users/me": profile, "GET /users/me/balance": { balances: [], transactions: [] },
      "PATCH /users/me": { ...profile, customer_display_name: "Raka Drum" },
    });
    render(<ProfileSettings mode="customer" />);
    expect(await legal()).toHaveAttribute("readonly");
    expect(await legal()).toHaveAccessibleDescription(/^Terkunci/);
    const alias = screen.getByLabelText("Nama alias customer (tampil publik)");
    expect(alias).toHaveAccessibleDescription(/^Nama ini yang terlihat saat kamu memberi ulasan/);
    expect(screen.queryByLabelText(/^Nama alias host/)).not.toBeInTheDocument();
    fireEvent.change(alias, { target: { value: "Raka Drum" } });
    fireEvent.submit(alias.closest("form")!);
    expect(await screen.findByRole("heading", { name: "Raka Drum" })).toBeInTheDocument();
    const body = JSON.parse(String(api.mock.calls.find(([, init]) => init?.method === "PATCH")![1]?.body));
    expect(body).toMatchObject({ customer_display_name: "Raka Drum", name: "Raka Wijaya" });
    expect(body).not.toHaveProperty("owner_display_name"); // Alias mode lain tidak ikut terhapus.
  });

  test("belum terverifikasi: nama asli masih bisa diganti; mode owner menampilkan alias host", async () => {
    stubApi({ "GET /users/me": { ...profile, kyc_status: "PENDING" }, "GET /bank-accounts/me": [] });
    render(<ProfileSettings mode="owner" />);
    expect(await legal()).not.toHaveAttribute("readonly");
    expect(screen.getByLabelText("Nama alias host atau brand studio")).toHaveValue("Studio Senja");
    expect(screen.queryByLabelText(/^Nama alias customer/)).not.toBeInTheDocument();
  });

  test("admin tidak punya alias", async () => {
    login("superadmin");
    stubApi({ "GET /users/me": { ...profile, role: "superadmin" } });
    render(<ProfileSettings mode="owner" />);
    await legal();
    expect(screen.queryByLabelText(/^Nama alias/)).not.toBeInTheDocument();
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
