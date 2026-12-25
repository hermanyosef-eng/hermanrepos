import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test } from "vitest";
import { BlogAdmin } from "@/app/admin/blog/BlogAdmin";
import { PostEditor } from "@/app/admin/blog/PostEditor";
import { toHref } from "@/components/RichTextEditor";
import { setSession } from "@/lib/api";
import type { BlogPost } from "@/lib/types";
import { customer, render, router, stubApi } from "./helpers";

const post: BlogPost = {
  id: "p1", title: "Promo Akhir Tahun", slug: "promo", category: "pemberitahuan", content: "<p>Halo</p>", cover_url: "/sampul.jpg",
  status: "PUBLISHED", published_at: "2026-12-20T03:00:00Z", updated_at: "2026-12-21T03:00:00Z",
};

beforeEach(() => {
  setSession({ ...customer, user: { ...customer.user, role: "co_admin" } });
  // jsdom belum mendukung dialog modal.
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
});

const bodyOf = (api: ReturnType<typeof stubApi>, method: string) => JSON.parse(String(api.mock.calls.find(([, init]) => init?.method === method)?.[1]?.body)) as Record<string, string>;
const tool = (name: string) => within(screen.getByRole("toolbar", { name: "Format teks" })).getByRole("button", { name });

describe("/admin/blog", () => {
  test("menampilkan daftar artikel dan tombol ke halaman tulis", async () => {
    stubApi({ "GET /admin/blog/posts": [post, { ...post, id: "p2", title: "Belum jadi", status: "DRAFT", published_at: null, cover_url: "", category: "artikel" }] });
    const { container } = render(<BlogAdmin />);
    expect(screen.getByRole("link", { name: "Tulis Artikel Baru" })).toHaveAttribute("href", "/admin/blog/new");
    const list = await screen.findByRole("list");
    expect(list.closest("section")).toHaveClass("glass-panel");
    const [live, draft] = within(list).getAllByRole("listitem");
    expect(live).toHaveTextContent("Pemberitahuan");
    expect(live).toHaveTextContent("Terbit");
    expect(live).toHaveTextContent("20 Des 2026");
    expect(container.querySelector("img")).toHaveAttribute("src", "/sampul.jpg");
    expect(within(live).getByRole("link", { name: "Promo Akhir Tahun" })).toHaveAttribute("href", "/blog/promo");
    expect(within(live).getByRole("link", { name: "Edit Promo Akhir Tahun" })).toHaveAttribute("href", "/admin/blog/p1/edit");
    expect(draft).toHaveTextContent("Draf");
    expect(within(draft).queryByRole("link", { name: "Belum jadi" })).not.toBeInTheDocument();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  });

  test("hapus meminta konfirmasi", async () => {
    const api = stubApi({ "GET /admin/blog/posts": [post], "DELETE /admin/blog/posts/p1": { synced: true } });
    render(<BlogAdmin />);
    fireEvent.click(await screen.findByRole("button", { name: "Hapus Promo Akhir Tahun" }));
    expect(api).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Hapus artikel" }));
    await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/admin/blog/posts/p1"), expect.objectContaining({ method: "DELETE" })));
  });
});

describe("editor artikel", () => {
  test("toolbar lengkap", async () => {
    render(<PostEditor />);
    await screen.findByRole("toolbar", { name: "Format teks" });
    for (const name of [
      "Judul 1", "Judul 2", "Judul 3", "Tebal", "Miring", "Garis bawah", "Coret", "Warna teks", "Warna stabilo", "Daftar", "Daftar bernomor",
      "Rata kiri", "Rata tengah", "Rata kanan", "Rata kiri kanan", "Tautan", "Sisipkan gambar",
    ]) {
      expect(tool(name)).toBeInTheDocument();
    }
    expect(screen.getByRole("combobox", { name: "Font" })).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Isi artikel" })).toHaveAttribute("contenteditable", "true");
  });

  test("artikel baru: slug mengikuti judul, isi berformat dikirim sebagai HTML", async () => {
    const api = stubApi({ "POST /admin/blog/posts": { synced: true }, "POST /admin/blog/preview": { html: "<p><u>Halo</u></p>" } });
    render(<PostEditor />);
    await screen.findByRole("toolbar");
    fireEvent.change(screen.getByLabelText("Judul"), { target: { value: "Promo Akhir Tahun" } });
    expect(screen.getByLabelText("Slug")).toHaveValue("promo-akhir-tahun");

    // jsdom tidak bisa mengetik di contenteditable, jadi teksnya masuk lewat panel tautan.
    fireEvent.click(tool("Tautan"));
    fireEvent.change(screen.getByLabelText("Alamat tautan"), { target: { value: "contoh.id" } });
    fireEvent.click(screen.getByRole("button", { name: "Pasang tautan" }));
    fireEvent.click(tool("Judul 2"));
    fireEvent.click(tool("Rata tengah"));
    await waitFor(() => expect(tool("Judul 2")).toHaveAttribute("aria-pressed", "true"));

    fireEvent.click(tool("Sisipkan gambar"));
    fireEvent.change(screen.getByLabelText("URL gambar"), { target: { value: "https://a.test/a.jpg" } });
    fireEvent.change(screen.getByLabelText("Deskripsi gambar"), { target: { value: "Ruang utama" } });
    fireEvent.keyDown(screen.getByLabelText("Deskripsi gambar"), { key: "Enter" });
    expect(api).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Preview" }));
    expect((await screen.findByText("Halo")).tagName).toBe("U");
    expect(bodyOf(api, "POST").format).toBe("HTML");
    fireEvent.click(screen.getByRole("button", { name: "Kembali mengedit" }));

    api.mockClear();
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/admin/blog"));
    const sent = bodyOf(api, "POST");
    expect(sent).toMatchObject({ title: "Promo Akhir Tahun", slug: "promo-akhir-tahun", category: "artikel", status: "DRAFT", cover_url: "" });
    expect(sent.content).toContain('<h2 style="text-align: center;"><a href="https://contoh.id">contoh.id</a></h2>');
    expect(sent.content).toContain('<img src="https://a.test/a.jpg" alt="Ruang utama">');
  });

  test("format yang tersimpan tidak hilang saat artikel dibuka dan disimpan lagi", async () => {
    const content =
      '<h1>Satu</h1><p><u>a</u><s>b</s><span style="color: rgb(225, 29, 72); font-family: Georgia, serif;">c</span><mark data-color="#fde68a" style="background-color: #fde68a; color: inherit;">d</mark></p>';
    const api = stubApi({ "GET /admin/blog/posts/p1": { ...post, content }, "PUT /admin/blog/posts/p1": { synced: true } });
    render(<PostEditor id="p1" />);
    expect(await screen.findByLabelText("Judul")).toHaveValue("Promo Akhir Tahun");
    const area = await screen.findByRole("textbox", { name: "Isi artikel" });
    for (const tag of ["h1", "u", "s", "mark", "span[style*='Georgia']"]) expect(area.querySelector(tag), tag).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(bodyOf(api, "PUT").content).toBe(content));
  });

  test("kembali dengan perubahan yang belum disimpan meminta konfirmasi", async () => {
    render(<PostEditor />);
    const back = screen.getByRole("link", { name: "Kembali ke Daftar Blog" });
    expect(back).toHaveAttribute("href", "/admin/blog");
    fireEvent.change(screen.getByLabelText("Judul"), { target: { value: "Belum disimpan" } });
    fireEvent.click(back);
    expect(screen.getByText("Keluar tanpa menyimpan?")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Keluar" }));
    expect(router.push).toHaveBeenCalledWith("/admin/blog");
  });

  test("alamat tautan", () => {
    expect(["a.id", " https://a.id ", "/info/faqs", "mailto:a@b.id", ""].map(toHref)).toEqual(["https://a.id", "https://a.id", "/info/faqs", "mailto:a@b.id", ""]);
  });
});
