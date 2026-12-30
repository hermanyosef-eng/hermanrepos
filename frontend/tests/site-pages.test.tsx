import { fireEvent, screen, within } from "@testing-library/react";
import { beforeEach, expect, test } from "vitest";
import { PagesAdmin } from "@/app/admin/pages/PagesAdmin";
import { setSession } from "@/lib/api";
import type { Role, SitePage } from "@/lib/types";
import { customer, render, router, stubApi } from "./helpers";

const login = (role: Role) => setSession({ ...customer, user: { ...customer.user, role } });

const page = (slug: string, locale: string, title: string, editor: string | null = null): SitePage => ({
  slug, locale, title, content: `Isi ${title}`, updated_at: "2026-12-24T03:00:00Z", updated_by: editor && "a1", updated_by_name: editor,
});
const PAGES = [page("about-us", "id", "Tanya Jawab", "Sari"), page("about-us", "ar", "الأسئلة"), page("privacy", "id", "Privasi")];

beforeEach(() => router.replace.mockClear());

test("customer dan spaceowner diarahkan ke login admin", () => {
  const api = stubApi({});
  for (const role of ["customer", "spaceowner"] as const) {
    router.replace.mockClear();
    login(role);
    const { unmount } = render(<PagesAdmin />);
    expect(router.replace).toHaveBeenCalledWith("/admin/login");
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    unmount();
  }
  expect(api).not.toHaveBeenCalled();
});

test("co-admin mengedit, melihat preview, lalu menyimpan", async () => {
  login("co_admin");
  const api = stubApi({
    "GET /admin/pages": PAGES,
    "GET /admin/faqs": [],
    "POST /admin/blog/preview": { html: "<p><strong>Tiga</strong> hari</p>" },
    "PUT /admin/pages/about-us": { ...page("about-us", "id", "FAQ Baru", "Budi"), content: "**Tiga** hari" },
  });
  render(<PagesAdmin />);
  fireEvent.click(await screen.findByRole("button", { name: "About Us" }));
  const title = await screen.findByLabelText("Judul");
  expect(title).toHaveValue("Tanya Jawab");
  expect(screen.getByText(/^Terakhir diperbarui oleh Sari pada /)).toBeInTheDocument();
  const save = () => screen.getByRole("button", { name: "Simpan Perubahan" });
  expect(save()).toBeDisabled();

  fireEvent.change(title, { target: { value: "FAQ Baru" } });
  fireEvent.change(screen.getByLabelText("Isi (Markdown)"), { target: { value: "**Tiga** hari" } });
  fireEvent.click(screen.getByRole("button", { name: "Preview" }));
  expect((await screen.findByText("Tiga")).tagName).toBe("STRONG");
  expect(screen.getByRole("heading", { name: "FAQ Baru" })).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Kembali mengedit" }));

  fireEvent.click(save());
  expect(await screen.findByText("Perubahan disimpan dan sudah tayang.")).toBeInTheDocument();
  const put = api.mock.calls.find(([, init]) => init?.method === "PUT");
  expect(JSON.parse(String(put?.[1]?.body))).toEqual({ locale: "id", title: "FAQ Baru", content: "**Tiga** hari" });
  expect(screen.getByText(/^Terakhir diperbarui oleh Budi pada /)).toBeInTheDocument();
  expect(save()).toBeDisabled();
});

test("tulisan tidak hilang saat berpindah halaman atau bahasa", async () => {
  login("superadmin");
  stubApi({ "GET /admin/pages": PAGES, "GET /admin/faqs": [] });
  render(<PagesAdmin />);
  fireEvent.click(await screen.findByRole("button", { name: "About Us" }));
  fireEvent.change(await screen.findByLabelText("Judul"), { target: { value: "Belum disimpan" } });
  expect(within(screen.getByRole("group", { name: "Halaman" })).getAllByRole("button").map((b) => b.textContent)).toEqual(["FAQ & Help", "About Us", "Privacy & Legal", "Contact Us"]);
  fireEvent.click(screen.getByRole("button", { name: "Privacy & Legal" }));
  expect(screen.getByLabelText("Judul")).toHaveValue("Privasi");
  expect(screen.getByText("Isi bawaan, belum pernah diedit")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "About Us" }));
  expect(screen.getByLabelText("Judul")).toHaveValue("Belum disimpan");

  fireEvent.change(screen.getByLabelText("Bahasa konten"), { target: { value: "ar" } });
  expect(screen.getByLabelText("Judul")).toHaveValue("الأسئلة");
  expect(screen.getByLabelText("Judul")).toHaveAttribute("dir", "rtl");
  fireEvent.change(screen.getByLabelText("Bahasa konten"), { target: { value: "de" } });
  expect(screen.getByText(/Bahasa ini belum punya isi/)).toBeInTheDocument();
});
