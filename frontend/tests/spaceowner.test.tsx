import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { UserList } from "@/app/admin/users/UserList";
import { Messages } from "@/app/(site)/messages/Messages";
import { OwnerDashboard } from "@/app/owner/dashboard/OwnerDashboard";
import { ProfileSettings } from "@/app/(site)/profile/ProfileSettings";
import { BookingPicker } from "@/app/(site)/spaces/[slug]/BookingPicker";
import { AccountMenu } from "@/components/AccountMenu";
import { Avatar, initials } from "@/components/Avatar";
import { ContactOwnerButton } from "@/components/ContactOwnerButton";
import { getSession, setSession } from "@/lib/api";
import type { Profile, Session } from "@/lib/types";
import { availability, customer, render, router, space, stubApi, stubXHR } from "./helpers";

const owner: Session = { ...customer, access_token: "token-baru", user: { ...customer.user, is_spaceowner: true, business_name: "Studio Raka" } };
const profile: Profile = {
  id: "u1", name: "Raka Putra", username: null, email: "raka@test.local", location: "Bandung", phone: null, role: "customer",
  is_active: true, is_verified: true, created_at: "2026-01-01T00:00:00Z", is_spaceowner: false, business_name: null, avatar_url: null,
};
const photo = "http://api/media/avatarx.png";

beforeEach(() => {
  // jsdom belum punya dialog modal dan object URL.
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  URL.createObjectURL = vi.fn(() => "blob:preview");
  URL.revokeObjectURL = vi.fn();
});

test("avatar: foto, inisial saat kosong, dan inisial saat fotonya rusak", () => {
  expect(initials("Raka Putra Wijaya")).toBe("RW");
  expect(initials(" dimas ")).toBe("D");
  expect(initials("田中太郎")).toBe("田");
  const { container, rerender } = render(<Avatar name="Raka Putra" />);
  expect(container).toHaveTextContent("RP");
  expect(container.firstElementChild).toHaveClass("rounded-full");
  rerender(<Avatar name="Raka Putra" url={photo} />);
  const img = container.querySelector("img");
  expect(img).toHaveAttribute("src", photo);
  fireEvent.error(img!);
  expect(container).toHaveTextContent("RP");
});

test("menu akun: customer mengaktifkan space owner lalu masuk ke dashboard dengan token baru", async () => {
  setSession(customer);
  const api = stubApi({ "GET /users/me": profile, "POST /users/me/become-spaceowner": owner });
  const { unmount } = render(<AccountMenu user={customer.user} token="token" />);
  fireEvent.click(screen.getByRole("button", { name: "Menu akun Raka" }));
  expect(screen.queryByRole("link", { name: "Space Owner Dashboard" })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Jadi Space Owner" }));

  const dialog = screen.getByRole("dialog", { name: "Jadi Space Owner" });
  expect(dialog).toHaveClass("glass-panel");
  fireEvent.change(await within(dialog).findByRole("textbox", { name: "Nama brand atau studio" }), { target: { value: "Studio Raka" } });
  expect(within(dialog).getByRole("textbox", { name: "Lokasi" })).toHaveValue("Bandung");
  fireEvent.change(within(dialog).getByRole("textbox", { name: "No. telepon" }), { target: { value: "081234567890" } });
  fireEvent.click(within(dialog).getByRole("button", { name: "Aktifkan Space Owner" }));

  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/owner/dashboard"));
  expect(JSON.parse(String(api.mock.calls.at(-1)?.[1]?.body))).toEqual({ business_name: "Studio Raka", location: "Bandung", phone: "081234567890" });
  expect(getSession()?.access_token).toBe("token-baru");
  unmount();

  render(<AccountMenu user={owner.user} token="token-baru" />);
  fireEvent.click(screen.getByRole("button", { name: "Menu akun Raka" }));
  expect(screen.getByRole("link", { name: "Space Owner Dashboard" })).toHaveAttribute("href", "/owner/dashboard");
  expect(screen.getByRole("link", { name: "Booking saya" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Jadi Space Owner" })).not.toBeInTheDocument();
});

test("profil: ajakan untuk customer, tombol dashboard dan nama brand untuk space owner", async () => {
  setSession(customer);
  stubApi({ "GET /users/me": profile });
  const { unmount } = render(<ProfileSettings />);
  expect(await screen.findByRole("button", { name: "Jadi Space Owner" })).toBeInTheDocument();
  expect(screen.queryByRole("textbox", { name: /Nama brand/ })).not.toBeInTheDocument();
  unmount();

  setSession(owner);
  stubApi({ "GET /users/me": { ...profile, is_spaceowner: true, business_name: "Studio Raka" } });
  render(<ProfileSettings />);
  expect(await screen.findByRole("link", { name: "Space Owner Dashboard" })).toHaveAttribute("href", "/owner/dashboard");
  expect(screen.getByRole("textbox", { name: /Nama brand/ })).toHaveValue("Studio Raka");
});

test("profil: foto diunggah dengan preview, ikut berubah di sesi, lalu dihapus", async () => {
  setSession(customer);
  const sent = stubXHR();
  const api = stubApi({ "GET /users/me": profile, "DELETE /users/me/avatar": { avatar_url: null } });
  const { container } = render(<ProfileSettings />);
  await screen.findByRole("button", { name: "Tambah Foto Profil" });
  const input = container.querySelector<HTMLInputElement>('input[type="file"]')!;
  const pick = (file: File) => fireEvent.change(input, { target: { files: [file] } });

  pick(new File(["halo"], "a.pdf", { type: "application/pdf" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Foto profil harus JPG, PNG, atau WebP");
  pick(new File([new Uint8Array(5 * 1024 * 1024 + 1)], "a.png", { type: "image/png" }));
  expect(screen.getByRole("alert")).toHaveTextContent("Ukuran foto profil maksimal 5 MB");
  expect(api).toHaveBeenCalledTimes(1);

  pick(new File(["x"], "a.png", { type: "image/png" }));
  expect(container.querySelector("img")).toHaveAttribute("src", "blob:preview");
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(screen.getByRole("progressbar", { name: "a.png" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Simpan profil" })).toBeDisabled();
  await act(async () => sent[0].reply(200, { avatar_url: photo }));
  expect(await screen.findByText("Foto profil disimpan.")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Simpan profil" })).toBeEnabled();
  expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
  expect(container.querySelector("img")).toHaveAttribute("src", photo);
  expect(getSession()?.user.avatar_url).toBe(photo);
  expect(screen.getByRole("button", { name: "Ganti Foto Profil" })).toBeInTheDocument();

  fireEvent.click(screen.getByRole("button", { name: "Hapus foto" }));
  expect(await screen.findByText("Foto profil dihapus.")).toBeInTheDocument();
  expect(container.querySelector("img")).not.toBeInTheDocument();
  expect(getSession()?.user.avatar_url).toBeNull();
});

test("space owner bisa booking space orang lain, tetapi tidak space sendiri", async () => {
  setSession(owner);
  stubApi({ "GET /spaces/s1/availability": availability });
  const contact = (ownerId: string) => <ContactOwnerButton spaceId="s1" spaceTitle="Ruang Gema" ownerId={ownerId} returnTo="/x" />;
  const own = "Ini space milikmu sendiri, jadi tidak bisa kamu booking.";
  const { unmount } = render(<><BookingPicker space={space} />{contact("o1")}</>);
  fireEvent.click(await screen.findByRole("radio", { name: /09\.00/ }).catch(() => screen.findByRole("button", { name: /09\.00/ })));
  expect(screen.queryByText(own)).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: /Hubungi pemilik/i })).toBeInTheDocument();
  unmount();

  render(<><BookingPicker space={{ ...space, provider_id: "u1" }} />{contact("u1")}</>);
  expect(await screen.findByText(own)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /Hubungi pemilik/i })).not.toBeInTheDocument();
});

test("dashboard owner terbuka untuk customer yang sudah naik", async () => {
  setSession(owner);
  const api = stubApi({});
  render(<OwnerDashboard />);
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/owner/analytics"), expect.anything()));
});

test("foto tampil di daftar pesan, header chat, dan daftar user admin", async () => {
  setSession(customer);
  window.history.replaceState(null, "", "/messages?c=c1");
  stubApi({
    "GET /conversations": [{
      id: "c1", space_id: "s1", space_title: "Ruang Gema", space_slug: "ruang-gema", customer_id: "u1", owner_id: "o1", other_name: "Dimas",
      other_avatar_url: photo, other_active: true, last_message: "Boleh", last_message_at: null, unread_count: 0,
    }],
    "GET /conversations/c1/messages": { messages: [], has_more: false },
  });
  const { container, unmount } = render(<Messages />);
  await waitFor(() => expect(container.querySelectorAll(`img[src="${photo}"]`)).toHaveLength(2));
  unmount();

  setSession({ ...customer, user: { ...customer.user, id: "a1", role: "superadmin" } });
  stubApi({ "GET /admin/users": [{ ...profile, avatar_url: photo, is_spaceowner: true }] });
  const admin = render(<UserList />);
  await waitFor(() => expect(admin.container.querySelectorAll(`img[src="${photo}"]`).length).toBeGreaterThan(0));
  expect(screen.getAllByText("Customer + Spaceowner").length).toBeGreaterThan(0);
});
