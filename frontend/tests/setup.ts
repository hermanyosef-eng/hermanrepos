import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { createTranslator } from "next-intl";
import { afterEach, vi } from "vitest";
import { MESSAGES, router } from "./helpers";

vi.mock("next/navigation", () => ({
  useRouter: () => router,
  usePathname: () => window.location.pathname,
  useSearchParams: () => new URLSearchParams(window.location.search),
  redirect: (url: string) => {
    throw new Error(`REDIRECT ${url}`);
  },
  forbidden: () => {
    throw new Error("FORBIDDEN");
  },
  notFound: () => {
    throw new Error("NOT_FOUND");
  },
}));

// Versi server next-intl hanya jalan di dalam request Next.js.
vi.mock("next-intl/server", () => ({ getLocale: async () => "id", getMessages: async () => MESSAGES.id, getTranslations: async (namespace: keyof typeof MESSAGES.id) => createTranslator({ locale: "id", messages: MESSAGES.id, namespace }) }));

// jsdom tidak menghitung layout, jadi tidak punya ResizeObserver.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
  router.push.mockClear();
  router.replace.mockClear();
  router.refresh.mockClear();
  window.history.replaceState(null, "", "/");
});

// Leaflet butuh ukuran elemen yang tidak ada di jsdom; petanya diperiksa di browser.
vi.mock("@/components/map/OsmMap", () => ({ default: () => null }));
