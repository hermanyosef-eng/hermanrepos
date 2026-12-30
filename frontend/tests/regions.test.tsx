import { beforeEach, describe, expect, test, vi } from "vitest";
import { getActiveLanguage } from "@/i18n/active";
import { getAvailableLocales, pickLocale, pickRegion } from "@/i18n/regions";
import { DEFAULT_REGION } from "@/lib/region-config";

const request = vi.hoisted(() => ({ cookies: {} as Record<string, string>, headers: {} as Record<string, string>, deployment: {} as object }));
vi.mock("next/headers", () => ({
  cookies: async () => ({ get: (name: string) => (name in request.cookies ? { value: request.cookies[name] } : undefined) }),
  headers: async () => new Headers(request.headers),
}));
vi.mock("@/lib/region-config", async (original) => {
  const real = await original<typeof import("@/lib/region-config")>();
  return { ...real, getRegionConfig: async () => ({ ...real.DEFAULT_REGION, ...request.deployment }) };
});

test.each([
  ["ID", ["id", "en"]],
  ["JP", ["ja", "en"]],
  ["AU", ["en", "zh-CN", "zh-TW"]],
  ["SG", ["en", "ms", "zh-CN", "zh-TW", "id"]],
  ["MY", ["ms", "en", "zh-CN", "zh-TW"]],
])("getAvailableLocales(%s)", (region, locales) => {
  expect(getAvailableLocales(region)).toEqual(locales);
});

test("negara yang tidak terdaftar memakai ID", () => {
  for (const code of [undefined, null, "", "XX", "US", "toString"]) expect(getAvailableLocales(code)).toEqual(["id", "en"]);
  expect(pickRegion("US", null, " au ", "JP")).toBe("AU");
});

test("bahasa yang tidak tersedia diganti bahasa bawaan negaranya", () => {
  expect(pickLocale("JP", "id")).toBe("ja");
  expect(pickLocale("AU", "ja")).toBe("en");
  expect(pickLocale("ID", "ar")).toBe("id");
  expect(pickLocale("JP", "en")).toBe("en");
  expect(pickLocale("AU", "zh")).toBe("zh-CN");
});

describe("bahasa yang aktif", () => {
  beforeEach(() => {
    Object.assign(request, { cookies: {}, headers: {}, deployment: {} });
    vi.stubEnv("TRUST_PROXY_HEADERS", "true");
  });

  test("urutannya pilihan sendiri, header proxy, lalu negara deployment", async () => {
    expect(DEFAULT_REGION.country).toBe("ID");
    expect(await getActiveLanguage()).toEqual({ region: "ID", locale: "id" });
    request.headers = { "cf-ipcountry": "JP" };
    expect(await getActiveLanguage()).toEqual({ region: "JP", locale: "ja" });
    request.cookies = { NEXT_REGION: "SG", NEXT_LOCALE: "zh-TW" };
    expect(await getActiveLanguage()).toEqual({ region: "SG", locale: "zh-TW" });
  });

  test("X-Country-Code dibaca kalau header CDN tidak mengenali negaranya", async () => {
    request.headers = { "cf-ipcountry": "XX", "x-country-code": "au" };
    expect(await getActiveLanguage()).toEqual({ region: "AU", locale: "en" });
  });

  test("header diabaikan kalau tidak ada proxy yang dipercaya", async () => {
    vi.stubEnv("TRUST_PROXY_HEADERS", "false");
    request.headers = { "cf-ipcountry": "JP", "x-country-code": "JP" };
    expect(await getActiveLanguage()).toEqual({ region: "ID", locale: "id" });
  });

  test("cookie bahasa dari negara lain tidak terbawa, dan APP_DEFAULT_LOCALE hanya untuk negara deployment", async () => {
    request.cookies = { NEXT_LOCALE: "id" };
    request.headers = { "cf-ipcountry": "JP" };
    request.deployment = { default_locale: "en" };
    expect(await getActiveLanguage()).toEqual({ region: "JP", locale: "ja" });
    request.cookies = {};
    request.headers = {};
    expect(await getActiveLanguage()).toEqual({ region: "ID", locale: "en" });
  });
});
