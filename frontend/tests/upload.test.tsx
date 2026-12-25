import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { MediaForm } from "@/components/SpaceMedia";
import { UploadProgressBar } from "@/components/UploadProgressBar";
import { PostEditor } from "@/app/admin/blog/PostEditor";
import { ApiError, setSession } from "@/lib/api";
import type { Media } from "@/lib/types";
import { customer, render, space, stubApi, stubXHR } from "./helpers";

const MB = 1024 * 1024;
const bar = () => screen.getByRole("progressbar");
const fill = () => bar().firstElementChild;

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:x");
  URL.revokeObjectURL = vi.fn();
});

function sized(name: string, type: string, size: number) {
  const file = new File(["x"], name, { type });
  Object.defineProperty(file, "size", { value: size });
  return file;
}

test("progress bar: 0%", () => {
  const { container } = render(<UploadProgressBar name="tour.mp4" size={12.5 * MB} loaded={0} status="uploading" />);
  expect(container.firstElementChild).toHaveClass("glass-panel", "rounded-full");
  expect(bar()).toHaveAttribute("aria-valuenow", "0");
  expect(fill()).toHaveStyle({ width: "0%" });
  expect(container).toHaveTextContent("tour.mp4");
  expect(container).toHaveTextContent("Mengupload…");
  expect(container).toHaveTextContent("0 MB / 12,5 MB");
});

test("progress bar: 50%, bisa dibatalkan", () => {
  const cancel = vi.fn();
  const { container } = render(<UploadProgressBar name="tour.mp4" size={12 * MB} loaded={6 * MB} status="uploading" onRemove={cancel} />);
  expect(bar()).toHaveAttribute("aria-valuenow", "50");
  expect(fill()).toHaveStyle({ width: "50%" });
  expect(fill()).toHaveClass("transition-[width,background-color]");
  expect(container).toHaveTextContent("50%");
  expect(container).toHaveTextContent("6 MB / 12 MB");
  fireEvent.click(screen.getByRole("button", { name: "Batalkan upload tour.mp4" }));
  expect(cancel).toHaveBeenCalledOnce();
});

test("progress bar: 100% diproses dulu, baru selesai", () => {
  const { container, rerender } = render(<UploadProgressBar name="a.jpg" size={2048} loaded={2048} status="processing" />);
  expect(bar()).toHaveAttribute("aria-valuenow", "100");
  expect(container).toHaveTextContent("Memproses…");
  rerender(<UploadProgressBar name="a.jpg" size={2048} loaded={0} status="done" />);
  expect(bar()).toHaveAttribute("aria-valuenow", "100");
  expect(container).toHaveTextContent("Selesai");
  expect(container).toHaveTextContent("2 kB / 2 kB");
});

test("progress bar: gagal menampilkan alasan dan tombol ulang", () => {
  const retry = vi.fn();
  const { container } = render(
    <UploadProgressBar name="a.jpg" size={MB} loaded={MB / 4} status="error" error={new ApiError("", 0, [], "NETWORK")} onRetry={retry} onRemove={() => {}} />,
  );
  expect(container).toHaveTextContent("Gagal: Server tidak bisa dihubungi. Cek koneksi lalu coba lagi.");
  expect(fill()).toHaveClass("bg-danger");
  fireEvent.click(screen.getByRole("button", { name: "Upload ulang a.jpg" }));
  expect(retry).toHaveBeenCalledOnce();
  expect(screen.getByRole("button", { name: "Hapus a.jpg" })).toBeInTheDocument();
});

const media: Media[] = [
  { media_type: "VIDEO", url: "/v.mp4", sort_order: 0 },
  ...[1, 2, 3, 4, 5].map((n): Media => ({ media_type: "IMAGE", url: `/${n}.jpg`, sort_order: n })),
];

test("edit media: simpan terkunci selama upload, lalu mengirim media lama dan baru", async () => {
  const sent = stubXHR();
  const api = stubApi({ "PUT /provider/spaces/s1/media": null });
  const onSaved = vi.fn(async () => {});
  render(<MediaForm space={{ ...space, media }} path="/provider/spaces/s1/media" token="token" onSaved={onSaved} />);
  fireEvent.click(screen.getByRole("button", { name: "Hapus Foto 2" }));

  fireEvent.click(screen.getByRole("button", { name: "Simpan foto & video" }));
  expect(await screen.findByText("Pilih minimal 5 foto, baru ada 4")).toBeInTheDocument();

  fireEvent.change(screen.getByLabelText(/Pilih foto ruangan/), { target: { files: [sized("baru.jpg", "image/jpeg", 1000), sized("besar.jpg", "image/jpeg", 11 * MB)] } });
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0].url).toBe("http://api.test/api/v1/provider/media");
  expect(sent[0].headers.Authorization).toBe("Bearer token");
  expect(screen.getByRole("button", { name: "Menunggu upload selesai…" })).toBeDisabled();
  act(() => sent[0].progress(600, 1200)); // total termasuk pembungkus multipart
  expect(screen.getByRole("progressbar", { name: "baru.jpg" })).toHaveAttribute("aria-valuenow", "50");

  // Koneksi putus, lalu diulang.
  await act(async () => sent[0].onerror?.());
  fireEvent.click(screen.getByRole("button", { name: "Upload ulang baru.jpg" }));
  await waitFor(() => expect(sent).toHaveLength(2));
  await act(async () => sent[1].reply(201, { media_type: "IMAGE", url: "/baru.jpg", sort_order: 0 }));
  expect(screen.getByText("Selesai")).toBeInTheDocument();

  // File terlalu besar tidak pernah dikirim dan menahan penyimpanan sampai dihapus.
  expect(screen.queryByRole("button", { name: "Upload ulang besar.jpg" })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Simpan foto & video" }));
  expect(await screen.findByText(/1 file gagal diupload/)).toBeInTheDocument();
  expect(api).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "Hapus besar.jpg" }));
  fireEvent.click(screen.getByRole("button", { name: "Simpan foto & video" }));
  await waitFor(() => expect(onSaved).toHaveBeenCalled());
  const body = JSON.parse(String(api.mock.calls[0][1]?.body)) as { media: Media[] };
  expect(body.media.map((m) => m.url)).toEqual(["/v.mp4", "/1.jpg", "/3.jpg", "/4.jpg", "/5.jpg", "/baru.jpg"]);
});

test("cover blog: upload mengisi URL, dan batal menghentikan request", async () => {
  const sent = stubXHR();
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
  render(<PostEditor />);
  const pick = () => fireEvent.change(screen.getByLabelText(/Upload gambar sampul/), { target: { files: [sized("sampul.png", "image/png", 1000)] } });
  pick();
  await waitFor(() => expect(sent).toHaveLength(1));
  const abort = vi.spyOn(sent[0], "abort");
  expect(screen.getByRole("button", { name: "Menunggu upload selesai…" })).toBeDisabled();
  await act(async () => void fireEvent.click(screen.getByRole("button", { name: "Batalkan upload sampul.png" })));
  expect(abort).toHaveBeenCalled();
  expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Simpan" })).toBeEnabled();

  pick();
  await waitFor(() => expect(sent).toHaveLength(2));
  await act(async () => sent[1].reply(201, { media_type: "IMAGE", url: "http://api/media/s.png", sort_order: 0 }));
  expect(screen.getByLabelText("URL gambar sampul")).toHaveValue("http://api/media/s.png");
});
