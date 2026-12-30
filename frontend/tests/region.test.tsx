import { render as renderPlain, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { ExploreClient } from "@/app/(site)/explore/ExploreClient";
import { HomeSearch } from "@/components/HomeSearch";
import { RegionBadge } from "@/components/Region";
import { EMPTY_FILTERS } from "@/lib/exploreFilters";
import type { Region } from "@/lib/types";
import { getRegion, visitorApi } from "@/lib/visitor";
import { inLocale, render, stubApi } from "./helpers";

const incoming = vi.hoisted(() => ({ headers: new Headers() }));
vi.mock("next/headers", () => ({ headers: async () => incoming.headers }));

const ID: Region = { country: "ID", supported: true, currency: "IDR" };
const US: Region = { country: "US", supported: false, currency: "" };

describe("meneruskan asal pengunjung dari server", () => {
  beforeEach(() => {
    incoming.headers = new Headers({ "CF-IPCountry": "AU", "X-Geo-Country": "JP", "X-Forwarded-For": "1.1.1.1, 36.64.0.1", Cookie: "rahasia=1" });
  });
  afterEach(() => vi.unstubAllEnvs());
  const sentHeaders = (request: ReturnType<typeof stubApi>) => request.mock.calls[0][1]?.headers;

  test("header pengunjung tidak dipakai tanpa TRUST_PROXY_HEADERS", async () => {
    const request = stubApi({ "GET /spaces": [] });
    await visitorApi("/spaces");
    expect(sentHeaders(request)).toEqual({});
  });

  test("di belakang proxy hanya negara dan alamat dari proxy terdekat yang diteruskan", async () => {
    vi.stubEnv("TRUST_PROXY_HEADERS", "true");
    const request = stubApi({ "GET /geo/me": ID });
    expect(await getRegion()).toEqual(ID);
    expect(sentHeaders(request)).toEqual({ "cf-ipcountry": "AU", "x-geo-country": "JP", "x-forwarded-for": "36.64.0.1" });
  });

  test("halaman tetap terbuka kalau /geo/me gagal", async () => {
    stubApi({});
    expect(await getRegion()).toBeNull();
  });
});

describe("badge wilayah", () => {
  test.each([
    ["id", "JP", "JP · Jepang"],
    ["en", "AU", "AU · Australia"],
    ["ja", "JP", "JP · 日本"],
    ["ar", "ID", "ID · إندونيسيا"],
  ] as const)("bahasa %s, negara %s", (locale, country, text) => {
    renderPlain(inLocale(locale, <RegionBadge region={{ ...ID, country }} />));
    expect(screen.getByText(text)).toBeInTheDocument();
  });

  test("tidak tampil kalau negaranya tidak diketahui", () => {
    const { container } = render(<RegionBadge region={{ ...US, country: "" }} />);
    expect(container.querySelector(".badge")).toBeNull();
    render(<RegionBadge region={null} />);
    expect(screen.queryByText(/·/)).not.toBeInTheDocument();
  });
});

describe("negara yang belum dilayani", () => {
  test("Explore menjelaskan alasannya dan tidak mencari", () => {
    const request = stubApi({});
    render(<ExploreClient region={US} categories={[]} cities={[]} initial={EMPTY_FILTERS} />);
    expect(screen.getByRole("status")).toHaveTextContent("LockinSpace belum tersedia di Amerika Serikat. Saat ini ruang bisa dipesan dari Indonesia, Australia, Jepang, Malaysia, dan Singapura.");
    expect(screen.queryByRole("search")).not.toBeInTheDocument();
    expect(request).not.toHaveBeenCalled();
  });

  test("Home menampilkan badge, dan pencarian hanya di negara yang dilayani", () => {
    const { unmount } = render(<HomeSearch region={ID} categories={[]}>isi</HomeSearch>);
    expect(screen.getByText("ID · Indonesia")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Cari" })).toBeInTheDocument();
    unmount();
    render(<HomeSearch region={{ ...US, country: "" }} categories={[]}>isi</HomeSearch>);
    expect(screen.getByRole("status")).toHaveTextContent("Negara Anda tidak bisa dikenali");
    expect(screen.queryByRole("button", { name: "Cari" })).not.toBeInTheDocument();
    expect(screen.getByText("isi")).toBeInTheDocument();
  });
});
