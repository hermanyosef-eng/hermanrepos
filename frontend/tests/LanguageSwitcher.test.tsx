import { fireEvent, render as renderPlain, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { FloatingSpaceSearch } from "@/components/FloatingSpaceSearch";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { ActiveLanguageProvider } from "@/components/ActiveLanguage";
import { directionOf, LOCALES } from "@/i18n/config";
import { getAvailableLocales, REGION_LANGUAGES, type LanguageRegion, type RegionLocale } from "@/i18n/regions";
import { inLocale, router } from "./helpers";

const show = (region: LanguageRegion, locale: RegionLocale) =>
  renderPlain(
    inLocale(
      "en",
      <ActiveLanguageProvider value={{ region, locale }}>
        <LanguageSwitcher />
      </ActiveLanguageProvider>,
    ),
  );
const open = () => fireEvent.click(screen.getByRole("button", { expanded: false }));

afterEach(() => {
  document.cookie = "NEXT_LOCALE=; path=/; max-age=0";
});

test.each([
  ["ID", "id", "ID", ["Bahasa Indonesia", "English"]],
  ["JP", "ja", "JA", ["日本語", "English"]],
  ["AU", "zh-TW", "繁", ["English", "简体中文", "繁體中文"]],
  ["SG", "en", "EN", ["English", "Bahasa Melayu", "简体中文", "繁體中文", "Bahasa Indonesia"]],
] as const)("di %s menu hanya berisi bahasa negara itu", (region, locale, label, names) => {
  show(region, locale);
  const trigger = screen.getByRole("button", { name: `Language, ${REGION_LANGUAGES[locale].name}` });
  expect(trigger).toHaveTextContent(label);
  expect(trigger).toHaveClass("glass-pill");
  open();
  const menu = screen.getByRole("group", { name: "Language" });
  expect(menu).toHaveClass("glass-panel");
  const options = within(menu).getAllByRole("button");
  expect(options.map((o) => o.textContent)).toEqual(names);
  expect(options.map((o) => o.lang)).toEqual(getAvailableLocales(region));
  expect(within(menu).getByRole("button", { pressed: true })).toHaveTextContent(REGION_LANGUAGES[locale].name);
});

test("memilih bahasa menyimpan cookie dan memuat ulang teks tanpa pindah halaman", () => {
  show("SG", "en");
  open();
  fireEvent.click(screen.getByRole("button", { name: "简体中文" }));
  expect(document.cookie).toContain("NEXT_LOCALE=zh-CN");
  expect(router.refresh).toHaveBeenCalledOnce();
  expect(router.push).not.toHaveBeenCalled();
  expect(screen.queryByRole("group")).not.toBeInTheDocument();
});

test("memilih bahasa yang sama hanya menutup menu, Escape juga menutupnya", () => {
  show("ID", "id");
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
