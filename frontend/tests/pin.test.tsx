import { fireEvent, screen } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { PinDialog } from "@/components/PinDialog";
import { api } from "@/lib/api";
import { render } from "./helpers";

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
});

const reply = (status: number, data: unknown, code?: string) =>
  Response.json({ success: !code, message: code ?? "OK", data, error: code ? { code } : null }, { status });

test("request yang butuh PIN diulang dengan token setelah PIN benar", async () => {
  const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
    if (url.endsWith("/pin")) return reply(200, { set: true });
    if (url.endsWith("/pin/verify")) return reply(200, { pin_token: "tok" });
    const token = (init?.headers as Record<string, string>)["X-PIN-Token"];
    return token === "tok" ? reply(201, { ok: true }) : reply(403, null, "PIN_REQUIRED");
  });
  vi.stubGlobal("fetch", fetchMock);
  render(<PinDialog />);
  const result = api<{ ok: boolean }>("/owner/payouts", { method: "POST", body: { amount: 1 } });
  fireEvent.change(await screen.findByLabelText("PIN 6 digit"), { target: { value: "402913" } });
  // findByRole, bukan getByRole: tombolnya baru "terlihat" setelah efek Modal membuka dialognya.
  fireEvent.click(await screen.findByRole("button", { name: "Lanjutkan" }));
  await expect(result).resolves.toEqual({ ok: true });
});

test("menutup dialog membatalkan request", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => (url.endsWith("/pin") ? reply(200, { set: false }) : reply(403, null, "PIN_REQUIRED"))));
  render(<PinDialog />);
  const result = api("/owner/payouts", { method: "POST" });
  const rejected = expect(result).rejects.toMatchObject({ code: "PIN_REQUIRED" });
  expect(await screen.findByRole("button", { name: "Kirim kode" })).toBeInTheDocument();
  fireEvent(screen.getByRole("dialog", { hidden: true }), new Event("cancel", { cancelable: true }));
  await rejected;
});
