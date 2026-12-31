import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { Waitlist } from "@/app/(site)/my-bookings/Waitlist";
import { WaitlistJoin } from "@/components/WaitlistJoin";
import { setSession } from "@/lib/api";
import { customer, render } from "./helpers";

const reply = (data: unknown) => Response.json({ success: true, message: "", data, error: null });

test("antre untuk jam yang terisi", async () => {
  setSession(customer);
  const sent: unknown[] = [];
  vi.stubGlobal("fetch", vi.fn(async (_: string, init?: RequestInit) => {
    sent.push(JSON.parse(String(init?.body)));
    return reply(null);
  }));
  render(<WaitlistJoin spaceId="s" roomId="r" hours={2} timezone="Asia/Jakarta" taken={[{ start_time: "2027-01-05T02:00:00Z", end_time: "2027-01-05T04:00:00Z", available: false, reason: "BOOKED" }]} />);
  fireEvent.click(await screen.findByRole("button", { name: "Masuk antrean" }));
  await waitFor(() => expect(sent).toEqual([{ space_id: "s", room_id: "r", start_time: "2027-01-05T02:00:00Z", hours: 2 }]));
  expect(await screen.findByRole("status")).toBeInTheDocument();
});

test("antrean yang dapat giliran punya tautan booking", async () => {
  setSession(customer);
  vi.stubGlobal("fetch", vi.fn(async () => reply([{ id: "w", space_id: "s", room_id: "r", title: "Studio", slug: "studio", timezone: "Asia/Jakarta", start_time: "2027-01-05T02:00:00Z", hours: 2, offered_at: "2027-01-02T00:00:00Z" }])));
  render(<Waitlist />);
  expect(await screen.findByRole("link", { name: "Pesan sekarang" })).toHaveAttribute("href", "/spaces/studio/book?room=r");
});
