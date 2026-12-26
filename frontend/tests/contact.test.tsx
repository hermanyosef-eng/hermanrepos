import { render as renderPlain, screen, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { MyBookings } from "@/app/(site)/my-bookings/MyBookings";
import SpacePage from "@/app/(site)/spaces/[slug]/page";
import { HostContact } from "@/components/HostContact";
import { setSession } from "@/lib/api";
import { availability, booking, customer, inLocale, render, space, stubApi } from "./helpers";

const contact = { phone: "+6281234567801", email: "halo@kemang.test" };

test("detail space: hanya tombol pesan, tanpa telepon dan email", async () => {
  stubApi({
    "GET /spaces/kontak": { ...space, slug: "kontak", owner: { name: "Kemang Creative Hub", avatar_url: null } },
    "POST /spaces/kontak/views": null,
    "GET /spaces/s1/availability": availability,
  });
  const { container } = render(await SpacePage({ params: Promise.resolve({ slug: "kontak" }) }));
  const card = within(screen.getByRole("heading", { name: "Kemang Creative Hub" }).closest("section")!);
  expect(card.getByRole("button", { name: /^Hubungi Host via Pesan/ })).toHaveTextContent("Hubungi Host via Pesan");
  expect(container.querySelector("a[href^='tel:'], a[href^='mailto:'], a[href*='wa.me']")).toBeNull();
});

test("Booking saya: kontak host tampil hanya di booking yang mendapatkannya dari backend", async () => {
  setSession(customer);
  stubApi({ "GET /bookings/me": [{ ...booking, host_contact: contact }, { ...booking, id: "b2", space_title: "Belum Bayar", status: "PENDING_PAYMENT", invoice_number: null, cancel_quote: null }] });
  render(<MyBookings />);
  const group = within(await screen.findByRole("group", { name: "Kontak host" }));
  expect(group.getByRole("link", { name: "Telepon: +6281234567801" })).toHaveAttribute("href", "tel:+6281234567801");
  expect(group.getByRole("link", { name: "Email: halo@kemang.test" })).toHaveAttribute("href", "mailto:halo@kemang.test");
  const whatsapp = group.getByRole("link", { name: "Chat WhatsApp" });
  expect(whatsapp).toHaveAttribute("href", "https://wa.me/6281234567801");
  expect(whatsapp).toHaveAttribute("rel", "noopener noreferrer");
});

test("telepon kantor tidak mendapat link WhatsApp, dan nomor tetap dari kiri ke kanan di bahasa Arab", () => {
  const { unmount } = render(<HostContact contact={{ phone: "+622112345678", email: "" }} />);
  expect(screen.getAllByRole("link")).toHaveLength(1);
  unmount();
  renderPlain(inLocale("ar", <HostContact contact={contact} />));
  expect(screen.getByText("+6281234567801")).toHaveAttribute("dir", "ltr");
  expect(screen.getByRole("link", { name: "مراسلة عبر واتساب" })).toBeInTheDocument();
});
