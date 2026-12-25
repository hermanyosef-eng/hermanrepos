import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { BookingFlow } from "@/app/(site)/spaces/[slug]/book/BookingFlow";
import { availability, render, router, space, stubApi } from "./helpers";

test("hari tutup tidak bisa dipilih dan tanggal awal jatuh di hari buka", async () => {
  stubApi({ "GET /spaces/s1/availability": availability });
  render(<BookingFlow space={space} />); // Hanya buka hari Senin.
  expect(await screen.findByRole("radio", { checked: true, name: /^Senin/ })).toBeEnabled();
  for (const day of screen.getAllByRole("radio", { name: /, tutup$/ })) expect(day).toBeDisabled();
});

test("mengganti durasi mengosongkan jam, memilih jam menampilkan total", async () => {
  stubApi({ "GET /spaces/s1/availability": availability });
  render(<BookingFlow space={space} />);
  await userEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  expect(screen.getByText("untuk 1 jam")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "2 jam" }));
  expect(screen.getByRole("button", { name: "Pilih jam mulai" })).toBeDisabled();
  await userEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  expect(screen.getByText("Rp350.000")).toBeInTheDocument();
});

test("tanpa login diarahkan masuk lalu kembali ke halaman booking", async () => {
  stubApi({ "GET /spaces/s1/availability": availability });
  render(<BookingFlow space={space} />);
  await userEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  await userEvent.click(screen.getByRole("button", { name: "Masuk & booking" }));
  expect(router.push).toHaveBeenCalledWith("/auth?next=%2Fspaces%2Fruang-gema%2Fbook");
});
