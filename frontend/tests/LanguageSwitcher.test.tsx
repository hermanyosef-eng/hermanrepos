import { fireEvent, render as renderPlain, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { FloatingSpaceSearch } from "@/components/FloatingSpaceSearch";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { directionOf, LOCALES, type AppLocale } from "@/i18n/config";
import { inLocale, router } from "./helpers";

const show = (locale: AppLocale = "en") => renderPlain(inLocale(locale, <LanguageSwitcher />));
const open = () => fireEvent.click(screen.getByRole("button", { expanded: false }));

afterEach(() => {
  document.cookie = "NEXT_LOCALE=; path=/; max-age=0";
});

test("tombol menampilkan kode bahasa aktif dan membuka tujuh pilihan", () => {
  show();
  const trigger = screen.getByRole("button", { name: "Language, English" });
  expect(trigger).toHaveTextContent("EN");
  expect(trigger).toHaveClass("glass-pill");
  open();
  const menu = screen.getByRole("group", { name: "Language" });
  expect(menu).toHaveClass("glass-panel");
  const options = within(menu).getAllByRole("button");
  expect(options.map((o) => o.textContent)).toEqual(["English", "Bahasa Indonesia", "日本語", "简体中文", "Français", "Deutsch", "العربية"]);
  expect(options.map((o) => o.lang)).toEqual(LOCALES.map((l) => l.code));
  expect(within(menu).getByRole("button", { pressed: true })).toHaveTextContent("English");
});

test("memilih bahasa menyimpan cookie dan memuat ulang teks tanpa pindah halaman", () => {
  show();
  open();
  fireEvent.click(screen.getByRole("button", { name: "العربية" }));
  expect(document.cookie).toContain("NEXT_LOCALE=ar");
  expect(router.refresh).toHaveBeenCalledOnce();
  expect(router.push).not.toHaveBeenCalled();
  expect(screen.queryByRole("group")).not.toBeInTheDocument();
});

test("memilih bahasa yang sama hanya menutup menu, Escape juga menutupnya", () => {
  show("id");
  open();
  fireEvent.click(screen.getByRole("button", { name: "Bahasa Indonesia" }));
  expect(router.refresh).not.toHaveBeenCalled();
  expect(screen.queryByRole("group")).not.toBeInTheDocument();
  open();
  fireEvent.keyDown(document, { key: "Escape" });
  expect(screen.queryByRole("group")).not.toBeInTheDocument();
});

test("isian pencarian tetap ada setelah bahasa diganti", () => {
  const categories = [{ id: "1", name: "Studio Musik", slug: "music-studio", icon: "music" }];
  const onSearch = vi.fn();
  const search = <FloatingSpaceSearch categories={categories} onSearch={onSearch} />;
  const { rerender } = renderPlain(inLocale("en", search));
  fireEvent.click(screen.getByRole("button", { name: "Music studio" }));
  fireEvent.change(screen.getByLabelText("Location / space"), { target: { value: "Kemang" } });
  fireEvent.change(screen.getByLabelText("Duration"), { target: { value: "4" } });
  rerender(inLocale("de", search));
  expect(screen.getByLabelText("Ort / Raum")).toHaveValue("Kemang");
  fireEvent.click(screen.getByRole("button", { name: "Suchen" }));
  expect(onSearch).toHaveBeenCalledWith({ category: "music-studio", query: "Kemang", date: "", duration: 4, capacity: 5 });
});

test("hanya bahasa Arab yang ditulis dari kanan", () => {
  expect(LOCALES.filter((l) => directionOf(l.code) === "rtl").map((l) => l.code)).toEqual(["ar"]);
});
