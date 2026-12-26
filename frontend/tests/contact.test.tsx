import { render as renderPlain, screen, within } from "@testing-library/react";
import { expect, test } from "vitest";
import SpacePage from "@/app/(site)/spaces/[slug]/page";
import { PublicContact } from "@/components/PublicContact";
import type { Space } from "@/lib/types";
import { availability, inLocale, render, space, stubApi } from "./helpers";

const contact: Partial<Space> = { public_phone: "+6281234567801", owner_contact_phone: "+6281234567801", owner_contact_email: "halo@kemang.test" };

test("detail space: kontak brand ada di kartu host", async () => {
  stubApi({
    "GET /spaces/kontak": { ...space, ...contact, slug: "kontak", owner: { name: "Kemang Creative Hub", avatar_url: null } },
    "POST /spaces/kontak/views": null,
    "GET /spaces/s1/availability": availability,
  });
  render(await SpacePage({ params: Promise.resolve({ slug: "kontak" }) }));
  const card = within(screen.getByRole("heading", { name: "Kemang Creative Hub" }).closest("section")!);
  expect(card.getByRole("link", { name: "Telepon: +6281234567801" })).toHaveAttribute("href", "tel:+6281234567801");
  expect(card.getByRole("link", { name: "Email: halo@kemang.test" })).toHaveAttribute("href", "mailto:halo@kemang.test");
  const whatsapp = card.getByRole("link", { name: "Chat WhatsApp" });
  expect(whatsapp).toHaveAttribute("href", "https://wa.me/6281234567801");
  expect(whatsapp).toHaveAttribute("rel", "noopener noreferrer");
});

test("telepon kantor tidak mendapat link WhatsApp, dan tanpa kontak tidak ada yang tampil", () => {
  const { container, unmount } = render(<PublicContact space={{ ...space, public_phone: "+622112345678" }} />);
  expect(screen.getAllByRole("link")).toHaveLength(1);
  expect(container.firstChild).toHaveClass("basis-full");
  unmount();
  expect(render(<PublicContact space={space} />).container).toBeEmptyDOMElement();
});

test("bahasa Arab: nomor tetap dibaca dari kiri ke kanan", () => {
  renderPlain(inLocale("ar", <PublicContact space={{ ...space, ...contact }} />));
  expect(screen.getByText("+6281234567801")).toHaveAttribute("dir", "ltr");
  expect(screen.getByRole("link", { name: "مراسلة عبر واتساب" })).toBeInTheDocument();
});
