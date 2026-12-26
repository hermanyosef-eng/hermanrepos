import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { SlotPicker } from "@/components/SlotPicker";
import { availability, render, stubApi } from "./helpers";

const PATH = "GET /spaces/s1/availability";

function show(data: unknown, onChange = vi.fn()) {
  const request = stubApi({ [PATH]: data });
  render(<SlotPicker spaceId="s1" roomId="r2" date="2030-01-07" duration={1} value={null} onChange={onChange} />);
  return { onChange, request };
}

test("slot yang tidak tersedia disabled dan tidak memicu callback", async () => {
  const { onChange } = show(availability);
  const booked = await screen.findByRole("button", { name: "Mulai 10.00, sudah terisi" });
  const past = screen.getByRole("button", { name: "Mulai 11.00, booking paling cepat untuk besok" });
  expect(booked).toBeDisabled();
  expect(past).toBeDisabled();
  await userEvent.click(booked);
  await userEvent.click(past);
  expect(onChange).not.toHaveBeenCalled();
});

test("klik slot kosong mengirim slot itu", async () => {
  const { onChange, request } = show(availability);
  const free = await screen.findByRole("button", { name: "Mulai 09.00" });
  expect(free).toBeEnabled();
  await userEvent.click(free);
  expect(onChange).toHaveBeenCalledExactlyOnceWith(availability.slots[0]);
  expect(String(request.mock.calls[0][0])).toContain("?room_id=r2&date=2030-01-07&duration=1");
});

test("menampilkan jam buka", async () => {
  show(availability);
  expect(await screen.findByText("Buka 09.00 – 12.00 WIB")).toBeInTheDocument();
});

test("hari tutup dan hari penuh dijelaskan", async () => {
  show({ ...availability, is_closed: true, slots: [] });
  expect(await screen.findByText(/tutup di tanggal tersebut/)).toBeInTheDocument();
  show({ ...availability, slots: availability.slots.slice(1) });
  expect(await screen.findByText(/Tidak ada slot 1 jam yang tersisa/)).toBeInTheDocument();
});
