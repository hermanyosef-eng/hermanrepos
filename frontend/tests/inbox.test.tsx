import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { AdminTickets } from "@/app/admin/tickets/AdminTickets";
import { HelpCenter } from "@/app/(site)/help/HelpCenter";
import { MyTickets } from "@/app/(site)/help/tickets/MyTickets";
import { Messages } from "@/app/(site)/messages/Messages";
import { ContactOwnerButton } from "@/components/ContactOwnerButton";
import { NotificationBell } from "@/components/NotificationBell";
import { setSession } from "@/lib/api";
import type { ConversationView, NotificationList, Session, TicketDetail } from "@/lib/types";
import { customer, render, router, stubApi } from "./helpers";

const now = "2026-12-25T03:00:00Z";
const as = (role: Session["user"]["role"]): Session => ({ ...customer, user: { ...customer.user, id: role, role } });
const notifications: NotificationList = {
  unread_count: 1,
  notifications: [
    { id: "n1", type: "message.received", title: "Pesan dari Dimas", body: "Ruang Gema: Boleh", link_url: "/messages?c=c1", is_read: false, created_at: now },
    { id: "n2", type: "booking.created", title: "Booking dibuat", body: "Ruang Gema", link_url: "/my-bookings", is_read: true, created_at: now },
  ],
};

test("lonceng menampilkan jumlah, membuka daftar, dan menandai dibaca", async () => {
  const api = stubApi({ "GET /notifications": notifications, "PATCH /notifications/n1/read": null, "PATCH /notifications/read-all": null });
  render(<NotificationBell token="token" />);
  fireEvent.click(await screen.findByRole("button", { name: "Notifikasi, 1 belum dibaca" }));
  const panel = screen.getByRole("region", { name: "Notifikasi" });
  expect(panel).toHaveClass("glass-panel");
  const link = within(panel).getByRole("link", { name: /Pesan dari Dimas/ });
  expect(link).toHaveAttribute("href", "/messages?c=c1");

  fireEvent.click(within(panel).getByRole("button", { name: "Tandai semua dibaca" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/notifications/read-all"), expect.objectContaining({ method: "PATCH" })));
  fireEvent.click(link);
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/notifications/n1/read"), expect.anything()));
  expect(screen.queryByRole("region", { name: "Notifikasi" })).not.toBeInTheDocument();
});

test("lonceng tertutup dengan Escape", async () => {
  stubApi({ "GET /notifications": { unread_count: 0, notifications: [] } });
  render(<NotificationBell token="token" />);
  fireEvent.click(screen.getByRole("button", { name: "Notifikasi" }));
  expect(await screen.findByText("Belum ada notifikasi.")).toBeInTheDocument();
  fireEvent.keyDown(document, { key: "Escape" });
  expect(screen.queryByText("Belum ada notifikasi.")).not.toBeInTheDocument();
});

const contact = <ContactOwnerButton spaceId="s1" spaceTitle="Ruang Gema" returnTo="/spaces/ruang-gema" />;

test("Hubungi Pemilik: tamu diarahkan login, customer masuk ke chat, pemilik space tidak melihatnya", async () => {
  const { unmount } = render(contact);
  fireEvent.click(screen.getByRole("button"));
  expect(router.push).toHaveBeenLastCalledWith("/auth?next=%2Fspaces%2Fruang-gema");
  unmount();

  setSession(customer);
  const api = stubApi({ "POST /conversations": { id: "c1" } });
  const second = render(contact);
  fireEvent.click(screen.getByRole("button"));
  await waitFor(() => expect(router.push).toHaveBeenLastCalledWith("/messages?c=c1"));
  expect(api.mock.calls[0][1]?.body).toBe('{"space_id":"s1"}');
  second.unmount();

  setSession(as("spaceowner"));
  render(contact);
  expect(screen.queryByRole("button")).not.toBeInTheDocument();
});

const conversation: ConversationView = {
  id: "c1", space_id: "s1", space_title: "Ruang Gema", space_slug: "ruang-gema", customer_id: "u1", owner_id: "o1",
  other_name: "Dimas", other_avatar_url: null, other_active: true, last_message: "Boleh", last_message_at: now, unread_count: 0,
};
const message = (id: string, sender_id: string, body: string) => ({ id, sender_id, body, is_read: true, created_at: now });

test("chat memuat pesan lama tanpa duplikat dan mengirim dengan Enter", async () => {
  setSession(customer);
  window.history.replaceState(null, "", "/messages?c=c1");
  const routes: Record<string, unknown> = {
    "GET /conversations": [conversation],
    "GET /conversations/c1/messages": { messages: [message("m2", "o1", "Boleh")], has_more: true },
    "POST /conversations/c1/messages": message("m3", "u1", "Siap"),
  };
  const api = stubApi(routes);
  render(<Messages />);
  const log = await screen.findByRole("log");
  expect(await within(log).findByText("Boleh")).toBeInTheDocument();

  routes["GET /conversations/c1/messages"] = { messages: [message("m1", "u1", "Boleh bawa drum?")], has_more: false };
  fireEvent.click(within(log).getByRole("button", { name: "Muat pesan lama" }));
  await waitFor(() => expect(within(log).getAllByRole("listitem").map((li) => li.querySelector("p")?.textContent)).toEqual(["Boleh bawa drum?", "Boleh"]));
  expect(within(log).queryByRole("button")).not.toBeInTheDocument();

  routes["GET /conversations/c1/messages"] = { messages: [message("m2", "o1", "Boleh"), message("m3", "u1", "Siap")], has_more: true };
  const box = screen.getByRole("textbox", { name: "Tulis pesan" });
  fireEvent.change(box, { target: { value: "Siap" } });
  fireEvent.keyDown(box, { key: "Enter" });
  await waitFor(() => expect(within(log).getAllByRole("listitem")).toHaveLength(3));
  await waitFor(() => expect(box).toHaveValue(""));
  expect(within(log).queryByRole("button")).not.toBeInTheDocument();
  expect(api).toHaveBeenCalledWith(expect.stringContaining("/conversations/c1/messages"), expect.objectContaining({ method: "POST", body: '{"body":"Siap"}' }));
});

const ticket: TicketDetail = {
  id: "t1", user_id: "u1", user_name: "Raka", user_role: "customer", is_guest: false, guest_name: null, guest_email: null, guest_phone: null, subject: "Refund belum masuk", category: "refund", status: "IN_PROGRESS",
  created_at: now, updated_at: now,
  messages: [
    { id: "x1", sender_id: "u1", sender_name: "Raka", sender_role: "customer", body: "Sudah tiga hari", created_at: now },
    { id: "x2", sender_id: "a1", sender_name: "Admin Satu", sender_role: "co_admin", body: "Kami cek", created_at: now },
  ],
};

test("tiket customer: nama admin tidak ditampilkan dan tiket tertutup tidak bisa dibalas", async () => {
  setSession(customer);
  window.history.replaceState(null, "", "/help/tickets?t=t1");
  stubApi({ "GET /tickets/me": [ticket], "GET /tickets/t1": { ...ticket, status: "CLOSED" } });
  render(<MyTickets />);
  expect(await screen.findByText(/Tim LockinSpace/)).toBeInTheDocument();
  expect(screen.queryByText(/Admin Satu/)).not.toBeInTheDocument();
  expect(screen.getByText("Tiket ini sudah ditutup.")).toBeInTheDocument();
  expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
});

const guestTicket: TicketDetail = {
  ...ticket, id: "t2", user_id: null, user_name: "Sari", user_role: "guest", is_guest: true, guest_name: "Sari", guest_email: "sari@mail.com", guest_phone: "0812 3456 7890",
  subject: "Tidak bisa daftar", messages: [{ id: "x9", sender_id: null, sender_name: "Sari", sender_role: "guest", body: "Tombolnya mati", created_at: now }],
};

test("tiket admin: badge Guest dengan kontaknya, dan Registered", async () => {
  setSession(as("co_admin"));
  window.history.replaceState(null, "", "/admin/tickets?t=t2");
  stubApi({ "GET /admin/tickets": [ticket, guestTicket], "GET /tickets/t2": guestTicket });
  render(<AdminTickets />);
  const [member, guest] = within(await screen.findByRole("list", { name: "Daftar tiket" })).getAllByRole("listitem");
  expect(member).toHaveTextContent("Registered");
  expect(member).not.toHaveTextContent("Guest");
  expect(guest).toHaveTextContent("Guest");
  expect(guest).toHaveTextContent("sari@mail.com, 0812 3456 7890");
  expect(await screen.findByRole("link", { name: "sari@mail.com" })).toHaveAttribute("href", "mailto:sari@mail.com");
  expect(screen.getByRole("link", { name: "0812 3456 7890" })).toHaveAttribute("href", "tel:081234567890");
  expect(screen.getByText("Balasanmu dikirim ke email guest.")).toBeInTheDocument();
});

const fill = (label: string | RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

test("/help untuk guest: kontak wajib diisi dan tiket dikirim tanpa token", async () => {
  const api = stubApi({ "POST /tickets": guestTicket });
  render(<HelpCenter />);
  expect(screen.getByRole("link", { name: /Baca FAQ & Help/ })).toHaveAttribute("href", "/info/faqs");
  for (const label of ["Nama lengkap", /^Email/, "No. telepon"]) expect(screen.getByLabelText(label)).toBeRequired();
  expect(screen.queryByRole("heading", { name: "Riwayat tiketmu" })).not.toBeInTheDocument();
  fill("Nama lengkap", "Sari");
  fill(/^Email/, "sari@mail.com");
  fill("No. telepon", "0812 3456 7890");
  fill("Subjek", "Tidak bisa daftar");
  fill("Kategori", "account");
  fill(/^Pesan/, "Tombolnya mati");
  fireEvent.click(screen.getByRole("button", { name: "Kirim tiket" }));
  expect(await screen.findByText("sari@mail.com")).toBeInTheDocument();
  const [, init] = api.mock.calls[0];
  expect(init?.headers).not.toHaveProperty("Authorization");
  expect(JSON.parse(String(init?.body))).toEqual({
    guest_name: "Sari", guest_email: "sari@mail.com", guest_phone: "0812 3456 7890", subject: "Tidak bisa daftar", category: "account", body: "Tombolnya mati",
  });
  fireEvent.click(screen.getByRole("button", { name: "Kirim tiket lain" }));
  expect(screen.getByLabelText("Subjek")).toHaveValue("");
});

test("/help untuk user login: formulir singkat dan riwayat tiket", async () => {
  setSession(customer);
  const api = stubApi({ "GET /tickets/me": [ticket], "POST /tickets": ticket });
  render(<HelpCenter />);
  expect(await screen.findByRole("link", { name: /Refund belum masuk/ })).toHaveAttribute("href", "/help/tickets?t=t1");
  for (const label of ["Nama lengkap", /^Email/, "No. telepon"]) expect(screen.queryByLabelText(label)).not.toBeInTheDocument();
  fill("Subjek", "Refund belum masuk");
  fill(/^Pesan/, "Sudah tiga hari");
  fireEvent.click(screen.getByRole("button", { name: "Kirim tiket" }));
  expect(await screen.findByText(/^Tiket terkirim/)).toBeInTheDocument();
  const post = api.mock.calls.find(([, init]) => init?.method === "POST");
  expect(post?.[1]?.headers).toMatchObject({ Authorization: "Bearer token" });
  expect(JSON.parse(String(post?.[1]?.body))).toEqual({ subject: "Refund belum masuk", category: "booking", body: "Sudah tiga hari" });
});

test("/help untuk admin mengarah ke tiket masuk", () => {
  setSession(as("co_admin"));
  render(<HelpCenter />);
  expect(screen.getByRole("link", { name: "Buka tiket masuk" })).toHaveAttribute("href", "/admin/tickets");
  expect(screen.queryByRole("button", { name: "Kirim tiket" })).not.toBeInTheDocument();
});

test("tiket admin: filter dan ganti status", async () => {
  setSession(as("co_admin"));
  window.history.replaceState(null, "", "/admin/tickets?t=t1");
  const api = stubApi({ "GET /admin/tickets": [ticket], "GET /tickets/t1": ticket, "PATCH /admin/tickets/t1/status": ticket });
  render(<AdminTickets />);
  fireEvent.change(await screen.findByRole("combobox", { name: "Status tiket" }), { target: { value: "RESOLVED" } });
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/admin/tickets/t1/status"), expect.objectContaining({ body: '{"status":"RESOLVED"}' })));
  fireEvent.click(screen.getByRole("button", { name: "Baru" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/admin/tickets?status=OPEN&category="), expect.anything()));
});
