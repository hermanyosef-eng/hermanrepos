import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { render as renderPlain, screen } from "@testing-library/react";
import { createTranslator } from "next-intl";
import { describe, expect, test } from "vitest";
import { FormError } from "@/components/FormError";
import { NotificationBell } from "@/components/NotificationBell";
import { SpaceTile } from "@/components/SpaceTile";
import { LOCALES } from "@/i18n/config";
import { ApiError } from "@/lib/api";
import { BACKEND_RULES, matchRule } from "@/lib/errorText";
import { formats } from "@/lib/format";
import { inLocale, MESSAGES, space, stubApi } from "./helpers";

/** {a: {b: "x"}} menjadi {"a.b": "x"}. */
function flatten(value: unknown, path = ""): Record<string, string> {
  if (typeof value === "string") return { [path]: value };
  return Object.assign({}, ...Object.entries(value as object).map(([k, v]) => flatten(v, path ? `${path}.${k}` : k))) as Record<string, string>;
}

/** Nama variabel dan tag, misalnya ["count", "<unit>"]. */
const slots = (text: string) => [...new Set([...text.matchAll(/\{([a-z]\w*)(?=[,}])/gi)].map((m) => m[1]).concat([...text.matchAll(/<(\w+)>/g)].map((m) => `<${m[1]}>`)))].sort();

const english = flatten(MESSAGES.en);
const OTHERS = LOCALES.filter((l) => l.code !== "en");

test("folder messages berisi tepat tujuh bahasa yang didukung", () => {
  expect(readdirSync("messages").sort()).toEqual(LOCALES.map((l) => `${l.code}.json`).sort());
});

// Fitur yang baru ditulis dalam bahasa Indonesia dan Inggris. Bahasa lain menampilkan teks Inggrisnya (i18n/fallback.ts).
const ENGLISH_ONLY = /^(nav\.(operations|system)$|admin\.(manage|totalAdmins|inactiveUsers)$|users\.usernameFixed$|errors\.USERNAME_LOCKED$|spaces\.pause(Title|Body|Active|Existing|Confirm)$|cancellation\.declineReason\w*$|bookings\.(payLeft|declineReason)$|tiers\.readOnly$|payouts\.own$|errors\.(PAYOUT_OWN|TOO_MANY_UNPAID|BOOKING_IN_PROGRESS|IDEMPOTENCY_CONFLICT)$|auth\.continue$|owner\.registerSpace$|spaces\.leaveNote$|admin\.(noMatches|searchSpaces\w*|filterStatus|status-\w+|pages|pageOf|previousPage|nextPage)$|space\.gallery$|bookings\.more(Aria)?$|reset\.|meta\.(forgot|reset)Password$|errors\.RESET_EXPIRED$|cancellation\.(approveTitle|declineTitle|refund(Mine|Customer)|feeKept|(approve|decline)Note)$|onboarding\.unlink(Title|Confirm|Note|Last)$|admin\.(spacePaused|takenDownFor|takeDown\w+|todoPayouts)$|spaces\.(status-paused|(pause|resume)\w*|takenDown|askAdmin)$|notifications\.takenDown$|explore\.(showingOf|more)$|bookings\.pay\w*$|errors\.PAYMENT_CLOSED$|webCheckin\.|explore\.durationHours$|meta\.(ownerSpaceCheckin|selfCheckin|staffCheckin)$|rules\.staffPin|errors\.(CHECKIN_CODE_UNKNOWN|CHECKIN_NO_BOOKING|STAFF_\w+)$)/;

describe.each(OTHERS)("$name", ({ code }) => {
  const written = flatten(JSON.parse(readFileSync(`messages/${code}.json`, "utf8")));
  const texts = flatten(MESSAGES[code]);

  test("punya kunci yang sama persis dengan bahasa Inggris", () => {
    expect(Object.keys(english).filter((k) => !(k in written) && (code === "id" || !ENGLISH_ONLY.test(k)))).toEqual([]);
    expect(Object.keys(written).filter((k) => !(k in english))).toEqual([]);
  });

  test("tidak ada teks kosong, dan variabelnya sama", () => {
    expect(Object.keys(texts).filter((k) => !texts[k].trim())).toEqual([]);
    expect(Object.keys(english).filter((k) => slots(texts[k]).join() !== slots(english[k]).join())).toEqual([]);
  });
});

test("semua teks bisa dirangkai menjadi kalimat untuk jumlah berapa pun", () => {
  for (const { code } of LOCALES) {
    const t = createTranslator({
      locale: code,
      messages: { all: Object.fromEntries(Object.entries(flatten(MESSAGES[code])).map(([k, v]) => [k.replaceAll(".", "_"), v])) },
      onError: (e) => {
        throw e;
      },
    }) as unknown as { markup: (key: string, values: Record<string, unknown>) => string };
    for (const [key, text] of Object.entries(flatten(MESSAGES[code]))) {
      for (const count of [0, 1, 2, 3, 11, 100]) {
        const values = Object.fromEntries(slots(text).map((s) => (s.startsWith("<") ? [s.slice(1, -1), (chunk: string) => chunk] : [s, s === "count" ? count : "nilai"])));
        const result = t.markup(`all.${key.replaceAll(".", "_")}`, values);
        expect(result, `${code} ${key}`).not.toMatch(/[{}]/);
      }
    }
  }
}, 30_000);

test("harga, jam, dan tanggal mengikuti bahasa dengan angka Latin", () => {
  expect(formats("id").money(350000, "IDR")).toBe("Rp350.000");
  expect(formats("en").money(350000, "IDR")).toBe("Rp350,000");
  expect(formats("fr").money(350000, "IDR")).toBe("Rp350\u00a0000");
  expect(formats("ar").money(350000, "IDR")).toBe("Rp350,000");
  expect(formats("id").money(1500, "AUD")).toBe("A$1.500");
  expect(formats("ja").money(5000, "JPY")).toBe("¥5,000");
  // Instan yang sama, dibaca di kota space masing-masing. Sydney sedang daylight saving di bulan Januari.
  expect(formats("id").localTime("2030-01-07T02:00:00Z", "Asia/Jakarta")).toMatch(/09.00 WIB$/);
  expect(formats("id").localTime("2030-01-07T02:00:00Z", "Australia/Sydney")).toMatch(/13.00 Sydney$/);
  expect(formats("id").clockIn("Asia/Jakarta", "2030-01-07T02:00:00Z")).toBe("09.00");
  expect(formats("de").clockIn("Asia/Jakarta", "2030-01-07T02:00:00Z")).toBe("09:00");
  expect(formats("fr").dayName(0)).toBe("dimanche");
  expect([0, 1, 2, 3, 4, 5, 6].map(formats("id").dayName)).toEqual(["Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"]);
  expect(formats("ja").dayNumber("2030-01-07")).toBe("7");
});

test("error backend diterjemahkan menurut kode dan aturannya", () => {
  const error = new ApiError("Data belum memenuhi syarat", 422, ["Minimal 5 foto ruangan, baru ada 3", "Kalimat baru"], "VALIDATION");
  const { rerender } = renderPlain(inLocale("en", <FormError error={error} />));
  expect(screen.getByRole("alert")).toHaveTextContent("Some details need fixing");
  expect(screen.getByText("At least 5 photos of the room are needed, you have 3")).toBeInTheDocument();
  expect(screen.getByText("Kalimat baru")).toBeInTheDocument();
  rerender(inLocale("fr", <FormError error={new ApiError("Durasi maksimal 72 jam per booking", 422, [], "BOOKING_RULE")} />));
  expect(screen.getByRole("alert")).toHaveTextContent("Une réservation dure 72 heures maximum");
});

test("notifikasi dan kategori diterjemahkan, tulisan orang tetap", async () => {
  const base = { is_read: true, created_at: "2026-12-25T03:00:00Z", link_url: "/x" };
  stubApi({
    "GET /notifications": {
      unread_count: 0,
      notifications: [
        { ...base, id: "1", type: "booking.created", title: "Booking dibuat", body: "Ruang Gema menunggu pembayaranmu. Slot lepas sendiri kalau batas waktunya lewat." },
        { ...base, id: "2", type: "message.received", title: "Pesan dari Dimas", body: "Ruang Gema: Boleh" },
      ],
    },
  });
  renderPlain(inLocale("de", <NotificationBell />));
  screen.getByRole("button").click();
  expect(await screen.findByText("Buchung erstellt")).toBeInTheDocument();
  expect(screen.getByText(/^Ruang Gema wartet auf deine Zahlung/)).toBeInTheDocument();
  expect(screen.getByText("Nachricht von Dimas")).toBeInTheDocument();
  expect(screen.getByText("Ruang Gema: Boleh")).toBeInTheDocument();

  const { rerender } = renderPlain(inLocale("ja", <SpaceTile space={space} />));
  expect(screen.getByText("音楽スタジオ")).toBeInTheDocument();
  rerender(inLocale("ja", <SpaceTile space={{ ...space, category_slug: "kolam", category_name: "Kolam" }} />));
  expect(screen.getByText("Kolam")).toBeInTheDocument();
});

describe("selaras dengan teks di services/", () => {
  const go = readdirSync("../services", { recursive: true, encoding: "utf8" })
    .filter((f) => f.endsWith(".go") && !f.endsWith("_test.go"))
    .map((f) => readFileSync(join("../services", f), "utf8"))
    .join("\n");

  test("setiap aturan masih ada di backend", () => {
    const templates = go.replace(/%[ds]/g, "#");
    expect(Object.values(BACKEND_RULES).filter((text) => !templates.includes(`"${text.replace(/\{[ab]\}/g, "#")}"`))).toEqual([]);
  });

  test("setiap aturan formulir di backend punya terjemahan", () => {
    // Hanya bisa muncul kalau API dipanggil langsung, karena formulirnya memakai pilihan tetap.
    const notInForms = /^(Role|Bahasa harus|Kategori harus|Urutan harus|Status|Zona waktu|Negara harus|State harus|Hari operasional|Media ke-|space_id|booking_id|col_span|URL banner|Status pembayaran)/;
    const rules = [...go.matchAll(/(?:append\(errs, (?:fmt\.Sprintf\()?|check\([^\n]*, )"([^"]+)"/g)].map((m) => m[1].replace(/%d/g, "3"));
    expect(rules.length).toBeGreaterThan(30);
    expect(rules.filter((r) => !notInForms.test(r) && !matchRule(r))).toEqual([]);
  });

  test("setiap kode error punya terjemahan", () => {
    // Webhook tidak pernah dijawab ke browser, dan halaman log hanya mengirim GET; tiga lainnya digabung menjadi INVALID_REQUEST.
    const skipped = ["INVALID_SIGNATURE", "METHOD_NOT_ALLOWED", "INVALID_STATUS", "INVALID_JSON", "INVALID_BODY", "INVALID_QUERY"];
    const codes = new Set([...go.matchAll(/http\.Status(?!OK\b|Created\b)\w+, "([A-Z_]+)"/g)].map((m) => m[1]));
    expect(codes.size).toBeGreaterThan(20);
    expect([...codes].filter((c) => !skipped.includes(c) && !(c in MESSAGES.en.errors))).toEqual([]);
  });
});
