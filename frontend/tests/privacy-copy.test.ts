import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const store = new Map<string, unknown>();
vi.mock("@/lib/pageStore", () => ({
  keep: async (key: string, value: unknown) => void store.set(key, value),
  kept: async (key: string) => store.get(key) ?? null,
}));
vi.mock("next-intl/server", () => ({ getLocale: async () => "id", getMessages: async () => ({ blog: {} }) }));

const ok = (data: unknown) => new Response(JSON.stringify({ success: true, data }), { headers: { "Content-Type": "application/json" } });

describe("salinan halaman Privacy", () => {
  beforeEach(() => {
    store.clear();
    vi.resetModules();
  });
  afterEach(() => vi.unstubAllGlobals());

  it("tetap tampil saat sumbernya mati", async () => {
    let up = true;
    vi.stubGlobal("fetch", async (url: string) => {
      if (!up) throw new TypeError("fetch failed");
      return ok(String(url).includes("/pages/privacy") ? { title: "Privasi", html: "<p>Isi terbaru</p>", locale: "id" } : []);
    });
    const { getPageBySlug } = await import("@/lib/content");
    expect((await getPageBySlug("privacy"))?.html).toContain("Isi terbaru");
    up = false;
    expect((await getPageBySlug("privacy"))?.html).toContain("Isi terbaru");
  });

  it("melempar error kalau belum pernah ada salinan", async () => {
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("fetch failed");
    });
    const { getPageBySlug } = await import("@/lib/content");
    await expect(getPageBySlug("privacy")).rejects.toThrow();
  });
});
