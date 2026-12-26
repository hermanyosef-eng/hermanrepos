import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { CareerList } from "@/app/(site)/careers/CareerList";
import { CareersAdmin } from "@/app/admin/careers/CareersAdmin";
import { setSession } from "@/lib/api";
import { requirementList } from "@/lib/careers";
import type { AdminCareer, Career } from "@/lib/types";
import { customer, render } from "./helpers";

const job = (id: string, title: string, change: Partial<Career> = {}): Career => ({
  id, title, department: null, location: null, employment_type: "FULL_TIME", description: null, requirements: "Teliti", apply_url: null, expires_at: null, ...change,
});
const JOBS = [
  job("1", "Backend Engineer", { department: "Engineering", location: "Jakarta", requirements: "- Golang\n\nPostgreSQL", apply_url: "https://forms.test/a", expires_at: "2027-01-31T03:00:00Z", description: "Tim kecil" }),
  job("2", "Community Manager", { department: "Marketing", employment_type: "CONTRACT", requirements: "Suka event musik", apply_url: "mailto:karier@test.local" }),
];

describe("halaman publik", () => {
  const titles = () => screen.queryAllByRole("heading", { level: 2 }).map((h) => h.textContent);
  const search = (value: string) => fireEvent.change(screen.getByRole("searchbox", { name: "Cari lowongan" }), { target: { value } });

  test("search bar menyaring menurut judul, requirement, dan lokasi setelah jeda singkat", async () => {
    render(<CareerList jobs={JOBS} />);
    expect(screen.getByPlaceholderText("Cari posisi atau requirement…").closest("label")).toHaveClass("glass-pill");
    search("community");
    expect(titles()).toHaveLength(2);
    await waitFor(() => expect(titles()).toEqual(["Community Manager"]));
    search("POSTGRESQL");
    await waitFor(() => expect(titles()).toEqual(["Backend Engineer"]));
    expect(screen.getByRole("status")).toHaveTextContent("1 lowongan");
    search("jakarta golang");
    await waitFor(() => expect(titles()).toEqual(["Backend Engineer"]));
    search("astronot");
    expect(await screen.findByRole("heading", { name: "Tidak ada hasil untuk “astronot”" })).toBeInTheDocument();
    search("");
    await waitFor(() => expect(titles()).toHaveLength(2));
  });

  test("filter departemen, dan jalan keluar saat pencarian tidak cocok di departemen itu", async () => {
    render(<CareerList jobs={JOBS} />);
    fireEvent.click(within(screen.getByRole("group", { name: "Departemen" })).getByRole("button", { name: "Marketing" }));
    expect(titles()).toEqual(["Community Manager"]);
    search("golang");
    fireEvent.click(await screen.findByRole("button", { name: "Cari di semua departemen" }));
    expect(titles()).toEqual(["Backend Engineer"]);
  });

  test("detail lowongan: batas waktu, poin requirement, dan tombol lamar", () => {
    render(<CareerList jobs={JOBS} />);
    const details = screen.getByText("Backend Engineer").closest("details")!;
    expect(details.open).toBe(false);
    fireEvent.click(screen.getByText("Backend Engineer"));
    expect(details.open).toBe(true);
    expect(details).toHaveTextContent("Berlaku hingga 31 Januari 2027");
    expect(within(details).getByText("Golang").tagName).toBe("LI");
    const link = details.querySelector("a")!;
    expect(link).toHaveTextContent("Lamar Sekarang");
    expect(link).toHaveAttribute("rel", "noopener noreferrer");
    expect(document.querySelector('a[href^="mailto:"]')).not.toHaveAttribute("target");
  });

  test("tanpa lowongan, dan lowongan tanpa link lamar", () => {
    const { unmount } = render(<CareerList jobs={[]} />);
    expect(screen.getByRole("heading", { name: "Belum ada lowongan yang dibuka" })).toBeInTheDocument();
    expect(screen.queryByRole("searchbox")).not.toBeInTheDocument();
    unmount();
    render(<CareerList jobs={[job("3", "Desainer")]} />);
    expect(document.querySelector('details a[href="/help"]')).toHaveTextContent("tulis ke tim kami");
  });

  test("tanda poin dan baris kosong dibuang", () => {
    expect(requirementList("- Go\n\n • SQL \n* C++\n-5 derajat")).toEqual(["Go", "SQL", "C++", "-5 derajat"]);
  });
});

describe("admin", () => {
  beforeEach(() => {
    HTMLDialogElement.prototype.showModal = function () { this.open = true; };
    HTMLDialogElement.prototype.close = function () { this.open = false; };
    setSession({ ...customer, user: { ...customer.user, role: "co_admin" } });
  });

  const LIST: AdminCareer[] = [
    { ...JOBS[0], is_active: true, status: "active" },
    { ...job("2", "Lama", { expires_at: "2026-01-01T00:00:00Z" }), is_active: true, status: "expired" },
    { ...job("3", "Mati"), is_active: false, status: "inactive" },
  ];
  /** API palsu yang menayangkan ulang lowongan begitu tanggalnya diganti. */
  function adminApi() {
    let list = LIST;
    const sent: [string, string, Partial<AdminCareer> | null][] = [];
    vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
      const method = init?.method ?? "GET";
      const id = new URL(url).pathname.split("/").at(-1);
      if (method !== "GET") {
        const body = init?.body ? (JSON.parse(String(init.body)) as Partial<AdminCareer>) : null;
        sent.push([method, id!, body]);
        if (body?.expires_at) list = list.map((j) => (j.id === id ? { ...j, ...body, status: "active" } : j));
      }
      return Response.json({ success: true, message: "OK", data: method === "GET" ? list : null, error: null });
    }));
    return sent;
  }
  const card = async (title: string) => within((await screen.findByRole("heading", { level: 2, name: title })).closest("li")!);
  const tab = (name: string) => fireEvent.click(screen.getByRole("button", { name }));

  test("badge dan tab status, tombol tayang ulang hanya di yang kedaluwarsa", async () => {
    adminApi();
    render(<CareersAdmin />);
    expect((await card("Backend Engineer")).getByText("Aktif")).toHaveClass("badge-success");
    expect((await card("Lama")).getByText("Kedaluwarsa")).toHaveClass("badge-warning");
    expect((await card("Mati")).getByText("Nonaktif")).toHaveClass("badge");
    expect(screen.getAllByText("Tampilkan Ulang / Perpanjang")).toHaveLength(1);
    tab("Nonaktif (1)");
    expect(screen.getAllByRole("listitem").map((li) => li.querySelector("h2")?.textContent)).toEqual(["Mati"]);
    tab("Semua (3)");
    expect(screen.getAllByRole("listitem")).toHaveLength(3);
  });

  test("tayang ulang: tanggal baru membuat lowongan aktif lagi", async () => {
    const sent = adminApi();
    render(<CareersAdmin />);
    fireEvent.click((await card("Lama")).getByRole("button", { name: "Tampilkan Ulang / Perpanjang: Lama" }));
    const dialog = within(screen.getByRole("dialog", { name: "Tampilkan ulang Lama" }));
    const input = dialog.getByLabelText<HTMLInputElement>("Tanggal kedaluwarsa baru");
    expect(input).toBeRequired();
    expect(Date.parse(input.value)).toBeGreaterThan(Date.now());
    fireEvent.change(input, { target: { value: "2099-01-01T09:00" } });
    fireEvent.click(dialog.getByRole("button", { name: "Tampilkan Ulang" }));
    await waitFor(() => expect(screen.queryByText("Kedaluwarsa")).not.toBeInTheDocument());
    expect(sent).toEqual([["PATCH", "2", { expires_at: new Date("2099-01-01T09:00").toISOString() }]]);
  });

  test("tambah, matikan, dan hapus lowongan", async () => {
    const sent = adminApi();
    render(<CareersAdmin />);
    fireEvent.click(await screen.findByRole("button", { name: "Tambah Lowongan" }));
    const dialog = within(screen.getByRole("dialog", { name: "Tambah Lowongan" }));
    expect(dialog.getByLabelText("Job title")).toBeRequired();
    expect(dialog.getByLabelText("Requirements")).toBeRequired();
    fireEvent.change(dialog.getByLabelText("Job title"), { target: { value: "Barista" } });
    fireEvent.change(dialog.getByLabelText("Requirements"), { target: { value: "Ramah\nTeliti" } });
    fireEvent.click(dialog.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(sent[0]).toEqual(["POST", "careers", {
      title: "Barista", department: null, location: null, employment_type: "FULL_TIME", description: null, requirements: "Ramah\nTeliti", apply_url: null, expires_at: null, is_active: true,
    }]);
    fireEvent.click(screen.getByRole("switch", { name: "Tampilkan Backend Engineer di halaman Karier" }));
    await waitFor(() => expect(sent[1]).toEqual(["PATCH", "1", { is_active: false }]));
    fireEvent.click(screen.getByRole("button", { name: "Hapus Mati" }));
    fireEvent.click(within(screen.getByRole("dialog", { name: "Hapus lowongan ini?" })).getByRole("button", { name: "Hapus" }));
    await waitFor(() => expect(sent[2]).toEqual(["DELETE", "3", null]));
  });
});
