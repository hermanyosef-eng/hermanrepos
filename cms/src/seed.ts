import type { Payload } from "payload";
import { importSite } from "./import.ts";

/** Isi lexical sederhana: satu paragraf per teks. */
const text = (...paragraphs: string[]) => ({
  root: {
    type: "root",
    format: "" as const,
    indent: 0,
    version: 1,
    direction: "ltr" as const,
    children: paragraphs.map((value) => ({
      type: "paragraph",
      format: "",
      indent: 0,
      version: 1,
      direction: "ltr",
      children: [{ type: "text", text: value, format: 0, style: "", mode: "normal", detail: 0, version: 1 }],
    })),
  },
});

const PHOTOS = ["photo-1598488035139-bdbb2231ce04", "photo-1511379938547-c1f69419868d", "photo-1519892300165-cb5542fb47c7"];
const NAMES = ["Open Mic Malam Jumat", "Workshop Podcast Pemula", "Kelas Foto Produk", "Jam Session Akustik", "Diskusi Komunitas Kreator", "Pameran Zine Lokal", "Pelatihan Sound Engineering",
  "Bazar Karya Ilustrator", "Nonton Bareng Film Pendek", "Kelas Dansa Terbuka", "Meetup Desainer", "Lokakarya Merajut", "Showcase Band Indie", "Seminar Bisnis Kreatif"];
const VENUES = [["Kemang Creative Hub", "Jakarta Selatan", "kemang-creative-hub"], ["Dago Studio Collective", "Bandung", "dago-studio-collective"]];
/** Film pendek terbuka milik Blender, sebagai contoh video. */
const VIDEO = "https://youtu.be/aqz-KE-bpKQ";

/** Admin pertama dari env, supaya halaman "buat akun pertama" tidak terbuka untuk siapa saja. */
export async function bootstrap(payload: Payload) {
  const { PAYLOAD_ADMIN_EMAIL: email, PAYLOAD_ADMIN_PASSWORD: password, PAYLOAD_SEED } = process.env;
  if (email && password && (await payload.count({ collection: "users" })).totalDocs === 0) {
    await payload.create({ collection: "users", data: { email, password } });
  }
  await importSite(payload);
  if (PAYLOAD_SEED === "true" && (await payload.count({ collection: "events" })).totalDocs === 0) await seed(payload);
}

/** Data contoh untuk development. */
async function seed(payload: Payload) {
  const posters: number[] = [];
  for (const [i, photo] of PHOTOS.entries()) {
    try {
      const res = await fetch(`https://images.unsplash.com/${photo}?w=900&q=70&fm=jpg&fit=crop`, { signal: AbortSignal.timeout(15000) });
      const data = Buffer.from(await res.arrayBuffer());
      const media = await payload.create({ collection: "media", data: { alt: "Poster" }, file: { data, name: `poster-${i + 1}.jpg`, mimetype: "image/jpeg", size: data.length } });
      posters.push(Number(media.id));
    } catch (err) {
      payload.logger.warn({ err }, "poster contoh tidak bisa diunduh"); // Tanpa internet event tampil tanpa poster.
    }
  }
  const today = Date.parse(`${new Date().toISOString().slice(0, 10)}T12:00:00Z`); // 19.00 WIB
  // Satu event kemarin (tersembunyi), sisanya tersebar ke depan; yang terakhir disematkan.
  for (const [i, title] of ["Acara yang Sudah Lewat", ...NAMES].entries()) {
    const start = today + (i === 0 ? -1 : i * 3) * 86_400_000;
    const [spaceName, city, spaceSlug] = VENUES[i % 2]!;
    await payload.create({
      collection: "events",
      data: {
        title,
        start: new Date(start).toISOString(),
        start_tz: "Asia/Jakarta",
        end: new Date(start + 2 * 3_600_000).toISOString(),
        end_tz: "Asia/Jakarta",
        spaceName,
        city,
        spaceSlug,
        photos: posters.slice(0, 2),
        youtube: i === NAMES.length ? VIDEO : undefined,
        pinned: i === NAMES.length,
        poster: posters[i % (posters.length || 1)],
        excerpt: `${title} di ${spaceName}, ${city}. Terbuka untuk umum.`,
        content: text(`${title} terbuka untuk umum. Datang 15 menit sebelum mulai.`, "Ini data contoh untuk development."),
        _status: "published",
      } as never,
    });
  }
  payload.logger.info("data contoh event dibuat");
}
