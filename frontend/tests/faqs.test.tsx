import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { FaqBrowser } from "@/app/(site)/info/faqs/FaqBrowser";
import { PagesAdmin } from "@/app/admin/pages/PagesAdmin";
import { setSession } from "@/lib/api";
import type { FaqEntry } from "@/lib/faqs";
import type { AdminFaq } from "@/lib/types";
import { getFaqs } from "@/lib/wordpress";
import { customer, render, stubXHR } from "./helpers";

const IMAGE = "http://api.test/media/panduan.png";

beforeEach(() => {
  // jsdom belum punya dialog modal dan object URL.
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  URL.createObjectURL = vi.fn(() => "blob:preview");
  URL.revokeObjectURL = vi.fn();
});

const entry = (id: string, category: string, question: string, text: string, image_url: string | null = null): FaqEntry => ({ id, category, question, text, html: `<p>${text}</p>`, image_url });
const ENTRIES = [
  entry("1", "Booking", "Berapa lama durasi booking?", "Maksimal 72 jam"),
  entry("2", "Cancellation & Refund", "Kapan refund masuk?", "Setelah pembatalan disetujui", IMAGE),
  entry("3", "Account & KYC", "Tidak bisa masuk", "Cek username dan password"),
];
const questions = () => screen.queryAllByRole("listitem").map((li) => li.querySelector("summary")!.textContent);
const search = (value: string) => fireEvent.change(screen.getByRole("searchbox", { name: "Cari bantuan" }), { target: { value } });

test("halaman publik: pencarian menyaring pertanyaan dan jawaban setelah jeda singkat", async () => {
  render(<FaqBrowser entries={ENTRIES} />);
  expect(screen.getByPlaceholderText("Cari pertanyaan atau topik bantuan…")).toBeInTheDocument();
  expect(questions()).toHaveLength(3);
  search("REFUND");
  expect(questions()).toHaveLength(3);
  await waitFor(() => expect(questions()).toEqual(["Kapan refund masuk?"]));
  expect(screen.getByRole("status")).toHaveTextContent("1 pertanyaan");
  search("password cek"); // Hanya ada di jawaban, urutannya terbalik.
  await waitFor(() => expect(questions()).toEqual(["Tidak bisa masuk"]));
  search("");
  await waitFor(() => expect(questions()).toHaveLength(3));
});

test("halaman publik: kategori, dan jalan ke /help saat tidak ada hasil", async () => {
  render(<FaqBrowser entries={ENTRIES} />);
  const pills = within(screen.getByRole("group", { name: "Kategori" }));
  expect(pills.getAllByRole("button").map((b) => b.textContent)).toEqual(["Semua", "Booking", "Pembatalan & refund", "Akun & KYC"]);
  fireEvent.click(pills.getByRole("button", { name: "Booking" }));
  expect(questions()).toEqual(["Berapa lama durasi booking?"]);
  search("refund");
  expect(await screen.findByRole("heading", { name: "Tidak ada hasil untuk “refund”" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Buat tiket bantuan" })).toHaveAttribute("href", "/help");
  fireEvent.click(screen.getByRole("button", { name: "Cari di semua kategori" }));
  expect(questions()).toEqual(["Kapan refund masuk?"]);
});

test("halaman publik: accordion membuka jawaban, gambarnya bisa diperbesar", () => {
  render(<FaqBrowser entries={ENTRIES} />);
  const answer = screen.getByText("Setelah pembatalan disetujui");
  const details = answer.closest("details")!;
  expect(details.open).toBe(false);
  fireEvent.click(screen.getByText("Kapan refund masuk?"));
  expect(details.open).toBe(true);
  fireEvent.click(screen.getByRole("button", { name: "Perbesar gambar untuk Kapan refund masuk?" }));
  const box = screen.getByRole("dialog", { name: "Kapan refund masuk?" });
  expect(within(box).getByRole("img")).toHaveAttribute("src", IMAGE);
  fireEvent.click(within(box).getByRole("button", { name: "Tutup" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

test("getFaqs: artikel kategori FAQ dan Help ikut, HTML-nya dibersihkan", async () => {
  const item = { id: "f1", locale: "id", category: "Booking", question: "A?", answer: "Isi", html: "<p>Isi</p><img src=x onerror=alert(1)>", image_url: null };
  const post = { title: "Refund <cepat>", slug: "refund", category: "faq", html: "<p>Tiga hari</p><script>x</script>", cover_url: "", published_at: "2026-12-02T00:00:00Z" };
  vi.stubGlobal("fetch", vi.fn(async (url: string) => Response.json({ success: true, message: "OK", data: url.includes("/faqs") ? [item] : [post], error: null })));
  const list = await getFaqs();
  expect(list.map((e) => [e.id, e.category, e.question, e.text])).toEqual([["f1", "Booking", "A?", "Isi"], ["refund", "General", "Refund <cepat>", "Tiga hari"]]);
  expect(list.map((e) => e.html).join()).not.toMatch(/onerror|<script/);
});

const faq = (n: number, change: Partial<AdminFaq> = {}): AdminFaq => ({
  id: `f${n}`, locale: "id", category: "Booking", question: `Pertanyaan ${n}`, answer: `Jawaban ${n}`, html: `<p>Jawaban ${n}</p>`, image_url: null, display_order: n - 1, is_active: true, ...change,
});

/** API palsu yang menyimpan perubahannya, supaya daftar yang dimuat ulang ikut berubah. */
function faqApi(list: AdminFaq[]) {
  const sent: [string, string, Record<string, unknown>][] = [];
  vi.stubGlobal("fetch", vi.fn(async (input: string, init?: RequestInit) => {
    const url = new URL(input);
    const path = url.pathname.replace("/api/v1", "");
    const method = init?.method ?? "GET";
    const body = init?.body ? JSON.parse(String(init.body)) : {};
    const id = path.split("/")[3];
    if (method !== "GET") sent.push([method, path, body]);
    if (method === "POST") list = [...list, faq(list.length + 1, { ...body, html: `<p>${body.answer}</p>` })];
    if (method === "PATCH") list = list.map((f) => (f.id === id ? { ...f, ...body } : f)).sort((a, b) => a.display_order - b.display_order);
    if (method === "DELETE") list = list.filter((f) => f.id !== id);
    const data = path === "/admin/faqs" && method === "GET" ? list.filter((f) => f.locale === url.searchParams.get("locale")) : [];
    return Response.json({ success: true, message: "OK", data, error: null });
  }));
  return sent;
}

const click = (name: string | RegExp) => fireEvent.click(screen.getByRole("button", { name }));
const fill = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });
const titles = () => screen.queryAllByRole("listitem").map((li) => li.querySelector("[aria-expanded]")?.textContent);
const open = async (list: AdminFaq[]) => {
  setSession({ ...customer, user: { ...customer.user, role: "co_admin" } });
  const sent = faqApi(list);
  render(<PagesAdmin />);
  await screen.findByRole("button", { name: "Tambah Pertanyaan" });
  if (list.length) await screen.findByText(list[0].question);
  return sent;
};

test("admin: + Tambah Pertanyaan menambah item baru beserta screenshot", async () => {
  const uploads = stubXHR();
  const sent = await open([faq(1)]);
  click("Tambah Pertanyaan");
  fill("Kategori", "Payment");
  fill("Pertanyaan", "Metode bayar apa saja?");
  fill("Jawaban (Markdown)", "Transfer bank");
  const picker = screen.getByLabelText(/Tambah screenshot/);
  fireEvent.change(picker, { target: { files: [new File(["<svg/>"], "a.svg", { type: "image/svg+xml" })] } });
  expect(await screen.findByText(/Gambar harus JPG, PNG, atau WebP/)).toBeInTheDocument();
  expect(uploads).toHaveLength(0);
  fireEvent.change(picker, { target: { files: [new File(["x"], "a.png", { type: "image/png" })] } });
  await waitFor(() => expect(uploads).toHaveLength(1));
  expect(uploads[0].url).toMatch(/\/admin\/faqs\/image$/);
  expect(screen.getByRole("progressbar", { name: "a.png" })).toBeInTheDocument();
  await act(async () => uploads[0].reply(201, { image_url: IMAGE }));
  expect(await screen.findByRole("img", { name: "Gambar panduan" })).toHaveAttribute("src", IMAGE);
  click("Simpan");
  await waitFor(() => expect(titles()).toEqual(["Pertanyaan 1", "Metode bayar apa saja?"]));
  expect(sent).toEqual([["POST", "/admin/faqs", { locale: "id", category: "Payment", question: "Metode bayar apa saja?", answer: "Transfer bank", image_url: IMAGE }]]);
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

test("admin: edit, hapus gambar, urutkan, nonaktifkan, dan hapus", async () => {
  const sent = await open([faq(1, { image_url: IMAGE }), faq(2), faq(3)]);
  click("Edit Pertanyaan 1");
  click("Hapus gambar");
  fill("Jawaban (Markdown)", "Baru");
  click("Simpan");
  await waitFor(() => expect(sent.at(-1)).toEqual(["PATCH", "/admin/faqs/f1", { category: "Booking", question: "Pertanyaan 1", answer: "Baru", image_url: null }]));

  await waitFor(() => expect(screen.getByRole("button", { name: "Turunkan Pertanyaan 1" })).toBeEnabled());
  expect(screen.getByRole("button", { name: "Naikkan Pertanyaan 1" })).toBeDisabled();
  click("Turunkan Pertanyaan 1");
  await waitFor(() => expect(titles()).toEqual(["Pertanyaan 2", "Pertanyaan 1", "Pertanyaan 3"]));

  const toggle = () => screen.getByRole("switch", { name: "Tampilkan “Pertanyaan 2” ke pengunjung" });
  await waitFor(() => expect(toggle()).toBeEnabled());
  fireEvent.click(toggle());
  await waitFor(() => expect(toggle()).toHaveAttribute("aria-checked", "false"));

  click("Hapus Pertanyaan 3");
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Hapus" }));
  await waitFor(() => expect(titles()).toEqual(["Pertanyaan 2", "Pertanyaan 1"]));
});

test("admin: cari cepat, buka jawaban, dan ganti bahasa", async () => {
  await open([faq(1), faq(2, { answer: "Soal diskon", html: "<p>Soal diskon</p>" }), faq(3, { locale: "ar", question: "سؤال" })]);
  fireEvent.change(screen.getByRole("searchbox"), { target: { value: "diskon" } });
  expect(titles()).toEqual(["Pertanyaan 2"]);
  expect(screen.queryByText("Soal diskon")).not.toBeInTheDocument();
  click("Pertanyaan 2");
  expect(screen.getByText("Soal diskon")).toBeInTheDocument();
  fireEvent.change(screen.getByLabelText("Bahasa konten"), { target: { value: "ar" } });
  expect((await screen.findByText("سؤال")).getAttribute("dir")).toBe("rtl");
  fireEvent.change(screen.getByLabelText("Bahasa konten"), { target: { value: "de" } });
  expect(await screen.findByText(/Bahasa ini belum punya pertanyaan/)).toBeInTheDocument();
});
