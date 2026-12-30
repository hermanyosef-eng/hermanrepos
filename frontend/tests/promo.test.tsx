import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { PromoDetail } from "@/app/(site)/promo/[code]/PromoDetail";
import { PromoRow } from "@/components/PromoRow";
import type { Promo } from "@/lib/types";
import { render } from "./helpers";

const promo: Promo = {
  code: "DAGO30", name: "Sesi foto diskon", discount_percent: 30, max_discount_amount: 200000, min_transaction: 0, currency: "IDR",
  starts_at: "2026-12-01T03:00:00Z", ends_at: "2027-01-09T03:00:00Z", description: "Untuk sesi foto.", terms: "Satu per booking.",
  image_url: "https://img.test/promo.webp", funded_by: "spaceowner", remaining: 20,
  windows: [{ days: [3], from: "09:00", to: "13:00" }, { days: [], from: "20:00", to: "00:00" }], min_hours: 2, room_names: ["Studio A"],
  spaces: [{ id: "s1", title: "Dago Studio", slug: "dago", city: "Bandung", image_url: "", currency: "IDR", price_from: 150000 }],
};

test("kartu promo menuju halaman detail dan menampilkan kode serta masa berlakunya", () => {
  render(<PromoRow title="Dari space owner" promos={[promo]} />);
  const card = screen.getByRole("link", { name: /Sesi foto diskon/ });
  expect(card).toHaveAttribute("href", "/promo/DAGO30");
  expect(card).toHaveTextContent("DAGO30");
  expect(card).toHaveTextContent(/Mulai 1 Des 2026 · Berakhir 9 Jan 2027/);
});

test("detail promo: syarat, tanpa batas waktu, dan booking membawa kodenya", () => {
  render(<PromoDetail promo={{ ...promo, starts_at: null, ends_at: null }} />);
  expect(screen.getByText("Tanpa batas waktu")).toBeInTheDocument();
  expect(screen.getByText("Satu per booking.")).toBeInTheDocument();
  for (const rule of ["Berlaku Rabu, jam 09.00–13.00", "Berlaku Setiap hari, jam 20.00–24.00", "Minimal 2 jam per booking", "Room: Studio A", "Maksimal Rp200.000"]) {
    expect(screen.getByText(rule)).toBeInTheDocument();
  }
  expect(screen.getByRole("link", { name: "Booking Dago Studio pakai voucher ini" })).toHaveAttribute("href", "/spaces/dago/book?voucher=DAGO30");
});
