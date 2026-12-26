import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { BookingFlow } from "@/app/(site)/spaces/[slug]/book/BookingFlow";
import { dateIn } from "@/lib/hours";
import { availability, price, render, router, space, stubApi } from "./helpers";

test("hari tutup tidak bisa dipilih dan tanggal awal jatuh di hari buka", async () => {
  stubApi({ "GET /spaces/s1/availability": availability });
  render(<BookingFlow space={space} />); // Hanya buka hari Senin.
  expect(await screen.findByRole("radio", { checked: true, name: /^Senin/ })).toBeEnabled();
  for (const day of screen.getAllByRole("radio", { name: /, tutup$/ })) expect(day).toBeDisabled();
  // Tidak ada booking di hari yang sama.
  const [today, tomorrow] = screen.getAllByRole("radio", { name: /\d/ });
  expect(today).toHaveAttribute("value", dateIn(space.timezone));
  expect(today).toBeDisabled();
  expect(today).toHaveAccessibleName(/booking paling cepat untuk besok$/);
  expect(tomorrow).toHaveAttribute("value", dateIn(space.timezone, 1));
  expect(screen.getByLabelText("Pilih tanggal lain")).toHaveAttribute("min", dateIn(space.timezone, 1));
});

test("mengganti durasi mengosongkan jam, memilih jam menampilkan total", async () => {
  stubApi({ "GET /spaces/s1/availability": availability, "POST /bookings/calculate": price });
  render(<BookingFlow space={space} />);
  await userEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  expect(await screen.findByText("total untuk 1 jam")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "2 jam" }));
  expect(screen.getByRole("button", { name: "Pilih jam mulai" })).toBeDisabled();
  await userEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  const summary = await screen.findByRole("region", { name: "Rincian harga" });
  expect(summary).toHaveTextContent("SubtotalRp350.000Biaya adminRp5.000Pajak (PPN 11%)Rp38.500Total bayarRp393.500");
  expect(screen.getAllByText("Rp393.500")).toHaveLength(2);
});

test("tanpa login diarahkan masuk lalu kembali ke halaman booking", async () => {
  stubApi({ "GET /spaces/s1/availability": availability, "POST /bookings/calculate": price });
  render(<BookingFlow space={space} />);
  await userEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  await screen.findByRole("region", { name: "Rincian harga" });
  await userEvent.click(screen.getByRole("button", { name: "Masuk & booking" }));
  expect(router.push).toHaveBeenCalledWith("/auth?next=%2Fspaces%2Fruang-gema%2Fbook");
});
