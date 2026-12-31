import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { MyBookings as MyBookingsPage } from "@/app/(site)/my-bookings/MyBookings";
import SpacePage from "@/app/(site)/spaces/[slug]/page";
import { setSession } from "@/lib/api";
import { availability, booking, customer, render, space, stubApi } from "./helpers";

const LABEL = "Space sedang tidak aktif";

async function openSpace(is_available: boolean) {
  const slug = is_available ? "aktif" : "nonaktif"; // React menyimpan hasil per slug
  stubApi({
    [`GET /spaces/${slug}`]: { ...space, slug, is_available },
    [`POST /spaces/${slug}/views`]: null,
    "GET /spaces/s1/availability": availability,
  });
  render(await SpacePage({ params: Promise.resolve({ slug }) }));
}

test("detail space: tombol Booking disabled saat owner nonaktif", async () => {
  await openSpace(false);
  expect(screen.getByRole("heading", { level: 1, name: "Ruang Gema" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: LABEL })).toBeDisabled();
  expect(screen.queryByText("Jam mulai")).not.toBeInTheDocument();
});

test("detail space: slot bisa dipilih saat owner aktif", async () => {
  await openSpace(true);
  expect(await screen.findByRole("button", { name: "Mulai 09.00" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: LABEL })).not.toBeInTheDocument();
});

test("Booking saya: Booking lagi disabled hanya untuk space yang nonaktif", async () => {
  const inactive = { ...booking, space_available: false, space_serving: false };
  stubApi({ "GET /bookings/me": [inactive, { ...booking, id: "b2", space_title: "Meja Panjang", space_available: true }] });
  setSession(customer);
  render(<MyBookingsPage />);

  expect(await screen.findByRole("button", { name: LABEL })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Ruang Gema" })).toBeInTheDocument(); // Judulnya membuka detail booking.
  expect(screen.queryByRole("link", { name: "Booking lagi Ruang Gema" })).not.toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Booking lagi Meja Panjang" })).toBeInTheDocument();
});
