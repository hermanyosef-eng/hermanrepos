import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { MyBookings } from "@/app/(site)/my-bookings/MyBookings";
import { SpaceReviews } from "@/app/(site)/spaces/[slug]/SpaceReviews";
import { OwnerCheckin } from "@/app/owner/checkin/OwnerCheckin";
import { OwnerReviews } from "@/app/owner/reviews/OwnerReviews";
import { setSession } from "@/lib/api";
import type { CheckinResult, MyBooking, Review } from "@/lib/types";
import { booking, customer, render, space, stubApi, stubXHR } from "./helpers";

const toast = vi.hoisted(() => vi.fn());
vi.mock("@/app/owner/OwnerShell", () => ({ useOwner: () => ({ toast }) }));
const camera = vi.hoisted(() => ({ scan: (_: string) => {}, stop: vi.fn(async () => {}), fail: null as Error | null }));
vi.mock("html5-qrcode", () => ({
  Html5QrcodeSupportedFormats: { QR_CODE: 0 },
  Html5Qrcode: class {
    async start(_camera: unknown, _config: unknown, onScan: (text: string) => void) {
      if (camera.fail) throw camera.fail;
      camera.scan = onScan;
    }
    stop = camera.stop;
    clear() {}
  },
}));

const TOKEN = "0123456789abcdef0123456789abcdef";
const review: Review = {
  id: "r1", reviewer_name: "Sari", room_name: "Studio B", rating: 4, comment: "Akustiknya bagus", photo_urls: ["http://api.test/api/v1/media/a.png"],
  owner_reply: "Terima kasih!", owner_replied_at: "2026-12-21T03:00:00Z", created_at: "2026-12-20T03:00:00Z", space_title: "Ruang Gema", space_slug: "ruang-gema",
};
const result: CheckinResult = {
  booking_id: "b1", invoice_number: "INV-ID-202612-0001", space_title: "Ruang Gema", start_time: booking.start_time, end_time: booking.end_time, duration_hours: 2,
  timezone: "Asia/Jakarta", status: "CHECKED_IN", checked_in_at: "2030-01-07T01:55:00Z", customer_name: "Sari", already_checked_in: false,
};
const past = { start_time: "2026-12-01T02:00:00Z", end_time: "2026-12-01T04:00:00Z", can_reschedule: false, cancel_quote: null };
const body = (mock: ReturnType<typeof stubApi>, path: string) => {
  const call = mock.mock.calls.find(([url, init]) => init?.method === "POST" && String(url).endsWith(path));
  return call && JSON.parse(String(call[1]?.body));
};
const showBookings = async (list: MyBooking[], routes = {}) => {
  const api = stubApi({ "GET /bookings/me": list, ...routes });
  render(<MyBookings />);
  await screen.findAllByRole("heading", { level: 2 });
  return api;
};

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  toast.mockClear();
  camera.stop.mockClear();
  camera.fail = null;
  setSession(customer);
});

describe("kartu booking", () => {
  test("booking lunas menampilkan QR dan kode cadangan", async () => {
    await showBookings([booking], { "GET /bookings/b1/checkin-qr": { ...result, status: "CONFIRMED", checked_in_at: null, checkin_token: TOKEN } });
    fireEvent.click(screen.getByRole("button", { name: "Tampilkan QR Check-in untuk Ruang Gema" }));
    const dialog = await screen.findByRole("dialog", { name: "Tiket check-in" });
    expect(await within(dialog).findByRole("img", { name: "QR check-in untuk Ruang Gema" })).toBeInTheDocument();
    expect(within(dialog).getByText("0123 4567 89ab cdef 0123 4567 89ab cdef")).toBeInTheDocument();
    expect(within(dialog).getByText("Jl. Uji 1, Jakarta")).toBeInTheDocument();
  });

  test("yang sudah check-in menampilkan jam kedatangan, tanpa tombol QR", async () => {
    await showBookings([{ ...booking, status: "CHECKED_IN", checked_in_at: "2030-01-07T01:55:00Z", can_reschedule: false, cancel_quote: null }]);
    expect(screen.getByText("Checked-in")).toHaveClass("badge-success");
    expect(screen.getByText(/^Tiba/)).toHaveTextContent("08.55 WIB");
    expect(screen.queryByRole("button", { name: /QR Check-in/ })).not.toBeInTheDocument();
  });

  test("tombol ulasan hanya untuk booking selesai yang belum diulas", async () => {
    await showBookings([
      { ...booking, ...past, id: "b2", status: "COMPLETED", can_review: false, space_title: "Sudah Diulas" },
      { ...booking, ...past, status: "COMPLETED", can_review: true },
    ]);
    expect(screen.getAllByRole("button", { name: /^Beri ulasan/ })).toHaveLength(1);
  });

  test("bintang: hover menampilkan pratinjau, klik menyimpannya, dan tombol kirim baru aktif setelah ada pilihan", async () => {
    await showBookings([{ ...booking, ...past, status: "COMPLETED", can_review: true }]);
    fireEvent.click(screen.getByRole("button", { name: "Beri ulasan untuk Ruang Gema" }));
    const dialog = screen.getByRole("dialog");
    const send = within(dialog).getByRole("button", { name: "Kirim Ulasan" });
    const star = (n: number) => within(dialog).getByRole("radio", { name: `${n} bintang` }).closest("label")!;
    const filled = () => dialog.querySelectorAll("svg.fill-amber-400").length;
    const hover = (n: number) => fireEvent(star(n), Object.assign(new MouseEvent("pointerover", { bubbles: true }), { pointerType: "mouse" }));

    fireEvent.change(within(dialog).getByRole("textbox"), { target: { value: "Bagus" } });
    expect(filled()).toBe(0);
    expect(send).toBeDisabled();
    ["Sangat Buruk", "Kurang", "Cukup", "Bagus", "Luar Biasa"].forEach((label, i) => {
      hover(i + 1);
      expect(filled()).toBe(i + 1);
      expect(within(dialog).getByText(label, { selector: "p" })).toBeInTheDocument();
    });
    expect(send).toBeDisabled(); // Hover saja belum memilih.

    fireEvent.click(within(dialog).getByRole("radio", { name: "2 bintang" }));
    fireEvent(star(5).parentElement!, new MouseEvent("pointerout", { bubbles: true }));
    expect(filled()).toBe(2);
    expect(within(dialog).getByText("Kurang")).toBeInTheDocument();
    expect(send).toBeEnabled();
  });

  test("ulasan terkirim dengan bintang, teks, dan foto yang sudah diupload; foto maksimal 3", async () => {
    const sent = stubXHR();
    vi.spyOn(URL, "createObjectURL").mockReturnValue("blob:foto");
    const api = await showBookings([{ ...booking, ...past, status: "COMPLETED", can_review: true }], { "POST /spaces/s1/reviews": review });
    fireEvent.click(screen.getByRole("button", { name: "Beri ulasan untuk Ruang Gema" }));
    const dialog = screen.getByRole("dialog");
    const send = within(dialog).getByRole("button", { name: "Kirim Ulasan" });
    fireEvent.click(within(dialog).getByRole("radio", { name: "4 bintang" }));
    fireEvent.change(within(dialog).getByRole("textbox"), { target: { value: " Akustiknya bagus " } });
    expect(send).toBeEnabled();

    const input = dialog.querySelector<HTMLInputElement>("input[type=file]")!;
    const file = (name: string, type = "image/png") => new File([name], name, { type });
    fireEvent.change(input, { target: { files: [file("a.png"), file("b.svg", "image/svg+xml"), file("c.png"), file("d.png")] } });
    expect(within(dialog).getAllByRole("progressbar")).toHaveLength(3);
    expect(input).toBeDisabled();
    expect(within(dialog).getByText(/Foto ulasan harus JPG, PNG, atau WebP/)).toBeInTheDocument();
    expect(send).toBeDisabled();

    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].url).toMatch(/\/bookings\/b1\/review\/photos$/);
    await act(async () => sent[0].reply(201, { image_url: "http://api.test/a.png" }));
    await waitFor(() => expect(sent).toHaveLength(2));
    await act(async () => sent[1].reply(201, { image_url: "http://api.test/c.png" }));
    fireEvent.click(within(dialog).getByRole("button", { name: "Hapus b.svg" }));
    fireEvent.click(within(dialog).getByRole("button", { name: "Kirim Ulasan" }));
    expect(await screen.findByText("Ulasanmu untuk Ruang Gema sudah tayang. Terima kasih!")).toBeInTheDocument();
    expect(body(api, "/spaces/s1/reviews")).toEqual({ booking_id: "b1", rating: 4, comment: "Akustiknya bagus", photo_urls: ["http://api.test/a.png", "http://api.test/c.png"] });
  });
});

describe("ulasan publik", () => {
  test("daftar ulasan dengan foto, balasan, dan halaman berikutnya", async () => {
    const second = { ...review, id: "r2", reviewer_name: "", comment: "Oke", photo_urls: [], owner_reply: null };
    const fetchMock = vi.fn(async (url: string) => {
      const page = new URL(url).searchParams.get("page");
      return Response.json({ success: true, message: "OK", data: { reviews: page === "1" ? [review] : [review, second], total: 2, has_more: page === "1" }, error: null });
    });
    vi.stubGlobal("fetch", fetchMock);
    render(<SpaceReviews space={{ id: "s1", avg_rating: 4.5, review_count: 2, owner: { name: "Kemang Creative Hub", avatar_url: null } }} />);
    expect(await screen.findByText("Akustiknya bagus")).toBeInTheDocument();
    expect(screen.getByText("Rating 4,5 dari 5, 2 ulasan")).toBeInTheDocument();
    expect(within(screen.getByRole("article")).getByRole("img", { name: "4 bintang" }).querySelectorAll(".fill-amber-400")).toHaveLength(4);
    expect(screen.getByText("Balasan dari Kemang Creative Hub")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Buka foto 1 dari Sari" }));
    expect(screen.getByRole("dialog", { name: "Foto 1 dari ulasan Sari" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Tampilkan ulasan lain" }));
    expect(await screen.findByRole("heading", { name: "Customer" })).toBeInTheDocument();
    expect(screen.getAllByRole("article")).toHaveLength(2); // Ulasan yang terkirim dua kali tidak tampil dobel.
  });
});

describe("space owner", () => {
  test("QR yang terbaca kamera langsung diverifikasi sekali", async () => {
    const api = stubApi({ "POST /owner/checkin/verify": result });
    render(<OwnerCheckin />);
    fireEvent.click(screen.getByRole("button", { name: "Nyalakan kamera" }));
    await screen.findByRole("button", { name: "Matikan kamera" });
    act(() => {
      camera.scan(TOKEN);
      camera.scan(TOKEN);
    });
    expect(await screen.findByRole("heading", { name: "Check-in berhasil" })).toBeInTheDocument();
    expect(screen.getByText("Sari")).toBeInTheDocument();
    expect(screen.getByText("2 jam")).toBeInTheDocument();
    expect(api).toHaveBeenCalledTimes(1);
    expect(body(api, "/verify")).toEqual({ token: TOKEN });
    expect(camera.stop).toHaveBeenCalledTimes(1);
  });

  test("tanpa kamera, kodenya bisa diketik", async () => {
    camera.fail = new Error("NotFoundError: Requested device not found");
    stubApi({ "POST /owner/checkin/verify": { ...result, already_checked_in: true } });
    render(<OwnerCheckin />);
    fireEvent.click(screen.getByRole("button", { name: "Nyalakan kamera" }));
    expect(await screen.findByText(/Kamera tidak tersedia/)).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText("Kode di bawah QR"), { target: { value: "0123 4567" } });
    fireEvent.click(screen.getByRole("button", { name: "Check-in dengan kode" }));
    expect(await screen.findByRole("heading", { name: "Sudah check-in sebelumnya" })).toBeInTheDocument();
    expect(screen.getByText(/^Pertama di-scan/)).toHaveTextContent("08.55 WIB");
  });

  test("izin kamera ditolak punya petunjuk sendiri", async () => {
    camera.fail = new Error("NotAllowedError: Permission denied");
    render(<OwnerCheckin />);
    fireEvent.click(screen.getByRole("button", { name: "Nyalakan kamera" }));
    expect(await screen.findByText(/Browser memblokir kamera/)).toBeInTheDocument();
  });

  test("balas ulasan", async () => {
    const plain = { ...review, owner_reply: null, owner_replied_at: null };
    const api = stubApi({ "GET /owner/reviews": { reviews: [plain], total: 1, has_more: false }, "POST /owner/reviews/r1/reply": { ...review, owner_reply: "Sampai jumpa!" } });
    render(<OwnerReviews />);
    fireEvent.click(await screen.findByRole("button", { name: "Balas ulasan Sari" }));
    fireEvent.change(screen.getByLabelText("Balasanmu untuk Sari"), { target: { value: " Sampai jumpa! " } });
    fireEvent.click(screen.getByRole("button", { name: "Kirim balasan" }));
    expect(await screen.findByRole("button", { name: "Edit balasan untuk Sari" })).toBeInTheDocument();
    expect(screen.getByText("Sampai jumpa!")).toBeInTheDocument();
    expect(body(api, "/reply")).toEqual({ reply: "Sampai jumpa!" });
    expect(toast).toHaveBeenCalledWith("Balasan sudah tayang.");
  });
});
