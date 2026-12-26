import { fireEvent, screen } from "@testing-library/react";
import { useState } from "react";
import { expect, test, vi } from "vitest";
import { LocationCard } from "@/components/LocationCard";
import { EMPTY_LOCATION, LocationFields } from "@/components/LocationFields";
import { postHref, slugify } from "@/lib/blog";
import { embedUrl, mapsLink, parseMapsUrl, parsePair, parsePoint, toLocation } from "@/lib/maps";
import { getFaqs, getPageBySlug, getPosts } from "@/lib/wordpress";
import { render, space } from "./helpers";

// lib/wordpress membaca alamatnya saat dimuat, jadi harus diisi sebelum import.
vi.hoisted(() => {
  process.env.CMS_PROVIDER = "wordpress";
  process.env.WORDPRESS_INTERNAL_API_URL = "http://wp.test/wp-json/wp/v2";
});

test("koordinat dibaca dari teks dan tautan Google Maps", () => {
  expect(parsePair("-6.2615, 106.8106")).toEqual({ lat: -6.2615, lng: 106.8106 });
  expect(parsePair("-6.2615")).toBeNull();
  expect(parsePair("-96, 106")).toBeNull();
  // Titik tempat (!3d!4d) menang atas tengah layar (@).
  expect(parseMapsUrl("https://www.google.com/maps/place/X/@-6.1,106.1,17z/data=!3m1!4b1!3d-6.2!4d106.8")).toEqual({ lat: -6.2, lng: 106.8 });
  expect(parseMapsUrl("https://www.google.com/maps/@-6.1,106.1,17z")).toEqual({ lat: -6.1, lng: 106.1 });
  expect(parseMapsUrl("https://maps.google.com/?q=-6.2,106.8")).toEqual({ lat: -6.2, lng: 106.8 });
  expect(parseMapsUrl("https://maps.app.goo.gl/abc")).toBeNull();
  expect(parsePoint({ ...EMPTY_LOCATION, latitude: "0", longitude: "0" })).toEqual({ lat: 0, lng: 0 });
  expect(toLocation(EMPTY_LOCATION)).toEqual({ latitude: null, longitude: null, google_maps_url: "" });
});

test("alamat embed memakai API key hanya jika ada", () => {
  const p = { lat: -6.2, lng: 106.8 };
  vi.stubEnv("NEXT_PUBLIC_GOOGLE_MAPS_API_KEY", "");
  expect(embedUrl(p)).toBe("https://maps.google.com/maps?q=-6.2,106.8&z=15&output=embed");
  vi.stubEnv("NEXT_PUBLIC_GOOGLE_MAPS_API_KEY", "kunci");
  expect(embedUrl(p)).toBe("https://www.google.com/maps/embed/v1/place?key=kunci&q=-6.2,106.8&zoom=15");
});

test("kartu lokasi: peta hanya tampil jika koordinatnya ada", () => {
  const { rerender } = render(<LocationCard space={space} />);
  expect(screen.getByTitle("Peta lokasi Ruang Gema")).toHaveAttribute("src", expect.stringContaining("-6.2615,106.8106"));
  expect(screen.getByRole("link", { name: "Buka di Google Maps" })).toHaveAttribute("href", mapsLink(space));
  const blank = { ...space, latitude: null, longitude: null };
  rerender(<LocationCard space={blank} />);
  expect(screen.queryByTitle(/Peta lokasi/)).not.toBeInTheDocument();
  expect(mapsLink(blank)).toContain(encodeURIComponent("Jl. Uji 1"));
  expect(mapsLink({ ...space, google_maps_url: "https://maps.app.goo.gl/abc" })).toBe("https://maps.app.goo.gl/abc");
});

test("formulir lokasi: tempel koordinat mengisi dua kolom dan memunculkan preview", async () => {
  function Form() {
    const [value, setValue] = useState(EMPTY_LOCATION);
    return <LocationFields value={value} onChange={setValue} />;
  }
  render(<Form />);
  fireEvent.change(screen.getByLabelText("Latitude"), { target: { value: "-6.2, 106.8" } });
  expect(screen.getByLabelText("Longitude")).toHaveValue("106.8");
  expect(await screen.findByTitle("Preview lokasi")).toBeInTheDocument();
  // Tautan tidak menimpa koordinat yang sudah diisi.
  fireEvent.change(screen.getByLabelText(/Tautan Google Maps/), { target: { value: "https://www.google.com/maps/@1,2,17z" } });
  expect(screen.getByLabelText("Latitude")).toHaveValue("-6.2");
});

test("slug dan alamat artikel", () => {
  expect(slugify("  Promo 50% & Café! ")).toBe("promo-50-cafe");
  expect(postHref("artikel", "promo")).toBe("/blog/promo");
  expect(postHref("faq", "refund")).toBe("/info/faqs");
  expect(postHref("help", "akun")).toBe("/info/faqs");
});

const wpPost = (slug: string, date: string, rendered: string) => ({ slug, date_gmt: date, date, title: { rendered: slug }, excerpt: { rendered: "" }, content: { rendered } });

const sitePage = { slug: "privacy", locale: "en", title: "Privacy", content: "", html: "<p>Isi dari database</p><img src=x onerror=alert(1)>", updated_at: "2026-12-01T00:00:00Z" };

/** Menjawab request ke API lokal dan WordPress sekaligus. */
function stubContent(local: unknown[], wp: unknown[]) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) =>
      input.includes("/api/v1/")
        ? Response.json({ success: true, message: "OK", data: input.includes("/pages/") ? sitePage : local, error: null })
        : Response.json(input.includes("/posts") ? wp : [], { headers: { "X-WP-TotalPages": "1" } }),
    ),
  );
}

test("/blog menggabungkan database dan WordPress tanpa menampilkan salinannya dua kali", async () => {
  stubContent(
    [{ title: "Lokal", slug: "lokal", category: "pemberitahuan", html: "<p>Isi</p>", cover_url: "", published_at: "2026-12-02T00:00:00Z" }],
    [wpPost("asli-wp", "2026-12-03T00:00:00", "<p>WP</p>"), wpPost("lokal-2", "2026-12-04T00:00:00", "<!-- lockinspace:p1 -->\n<p>Salinan</p>")],
  );
  const { posts, totalPages } = await getPosts();
  expect(posts.map((p) => p.slug)).toEqual(["asli-wp", "lokal"]);
  expect(posts[1].category).toBe("Pemberitahuan");
  expect(totalPages).toBe(1);
});

test("/info/privacy menampilkan artikel kategori Privacy di bawah isi dari database", async () => {
  stubContent([{ title: "Refund <cepat>", slug: "refund", category: "privacy", html: "<h1>Judul</h1><script>x</script>", cover_url: "", published_at: "2026-12-02T00:00:00Z" }], []);
  const page = await getPageBySlug("privacy");
  expect(page).toMatchObject({ title: "Privacy", excerpt: "Isi dari database", locale: "en" });
  expect(page?.html).toMatch(/^<p>Isi dari database<\/p>/);
  expect(page?.html).not.toContain("onerror");
  expect(page?.html).toContain("<h2>Refund &lt;cepat&gt;</h2><h2 class=\"rich-title\">Judul</h2>");
  expect(page?.html).not.toContain("<script>");
});

test("halaman /info tidak menampilkan isi lain saat API mati", async () => {
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("fetch failed")));
  await expect(getPageBySlug("privacy")).rejects.toThrow();
  await expect(getFaqs()).rejects.toThrow();
});

test("format dari editor bertahan di halaman publik, style lain dibuang", async () => {
  const html =
    '<p style="text-align:center"><u>a</u><s>b</s><span style="color:#e11d48;font-family:Georgia, serif">c</span><mark style="background-color:#fde68a">d</mark></p>';
  stubContent([{ title: "Format", slug: "format", category: "artikel", html: `${html}<p style="position:fixed" onclick="x()">e</p>`, cover_url: "", published_at: "2026-12-02T00:00:00Z" }], []);
  expect((await getPosts()).posts[0].html).toBe(`${html}<p>e</p>`);
});
