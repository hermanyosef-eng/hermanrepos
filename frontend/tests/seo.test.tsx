import { expect, test, vi } from "vitest";
import robots from "@/app/robots";
import sitemap from "@/app/sitemap";
import { OverviewTab } from "@/app/owner/dashboard/OverviewTab";
import { screen } from "@testing-library/react";
import { render, space } from "./helpers";

test("robots.txt menunjuk sitemap dan tidak membocorkan alamat admin", () => {
  vi.stubEnv("NEXT_PUBLIC_APP_URL", "https://lockin.test");
  const out = robots();
  expect(out.sitemap).toBe("https://lockin.test/sitemap.xml");
  expect(JSON.stringify(out)).not.toContain("admin");
});

test("sitemap memuat semua halaman space, dan tetap jalan kalau blog gagal", async () => {
  vi.stubEnv("NEXT_PUBLIC_APP_URL", "https://lockin.test");
  vi.spyOn(console, "error").mockImplementation(() => undefined);
  const request = vi.fn(async (input: string | URL) => {
      const url = new URL(String(input));
      if (!url.pathname.endsWith("/spaces")) return new Response(null, { status: 500 });
      const page = Number(url.searchParams.get("page"));
      const data = page === 1 ? [{ ...space, slug: "a" }, { ...space, slug: "b" }] : [{ ...space, slug: "c" }];
      return Response.json({ success: true, message: "OK", data, error: null }, { headers: { "X-Total-Count": "3" } });
    });
  vi.stubGlobal("fetch", request);
  const urls = (await sitemap()).map((x) => x.url);
  for (const path of ["/", "/explore", "/info/faqs", "/info/about-us", "/spaces/a", "/spaces/b", "/spaces/c"]) expect(urls).toContain(`https://lockin.test${path}`);
  expect(urls.filter((u) => /admin|owner\/|\/auth/.test(u))).toEqual([]);

  const calls = request.mock.calls.length;
  expect((await sitemap()).map((x) => x.url)).toEqual(urls);
  expect(request).toHaveBeenCalledTimes(calls); // Dijawab dari memori.
  vi.useFakeTimers({ now: Date.now() + 2 * 60_000 });
  await sitemap();
  vi.useRealTimers();
  expect(request.mock.calls.length).toBeGreaterThan(calls); // Blog tadi gagal, jadi daftarnya hanya disimpan sebentar.
});

test("dashboard owner tanpa space punya tombol daftar", () => {
  render(<OverviewTab data={{ total_views: 0, total_bookings: 0, active_bookings: 0, pending_cancellations: 0, spaces: [] } as never} />);
  expect(screen.getByRole("link", { name: "Daftarkan space" })).toHaveAttribute("href", "/owner/spaces/new");
});
