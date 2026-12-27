import { useLocale } from "next-intl";
import type { AppLocale } from "@/i18n/config";
import { zoneLabel } from "./hours";
import { SYMBOL, type Currency } from "./money";
import type { OperatingHours } from "./types";

function create(locale: AppLocale) {
  // Angka Latin dipakai juga di bahasa Arab, supaya harga dan jam sama dengan halaman pembayaran.
  const tag = locale === "ar" ? "ar-u-nu-latn" : locale;
  const date = (options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(tag, options);
  const number = new Intl.NumberFormat(tag, { maximumFractionDigits: 2 });
  const percent = new Intl.NumberFormat(tag, { style: "percent", maximumFractionDigits: 2 });
  const stars = new Intl.NumberFormat(tag, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
  const compact = new Intl.NumberFormat(tag, { notation: "compact", maximumFractionDigits: 1 });
  const megabyte = new Intl.NumberFormat(tag, { style: "unit", unit: "megabyte", maximumFractionDigits: 1 });
  const kilobyte = new Intl.NumberFormat(tag, { style: "unit", unit: "kilobyte", maximumFractionDigits: 0 });
  const millisecond = new Intl.NumberFormat(tag, { style: "unit", unit: "millisecond", maximumFractionDigits: 1 });
  const unit = (n: number, name: "day" | "hour" | "minute" | "second") => new Intl.NumberFormat(tag, { style: "unit", unit: name, unitDisplay: "long" }).format(n);
  // Spasi sempit pemisah ribuan Prancis tidak terlihat di Plus Jakarta Sans.
  const digitsOf = (n: number) => number.format(n).replace(/\u202f/g, "\u00a0");
  const time = { hour: "2-digit", minute: "2-digit", hourCycle: "h23" } as const;

  const dateTime = date({ weekday: "long", day: "numeric", month: "long", ...time });
  const fullTime = date({ day: "numeric", month: "long", year: "numeric", ...time });
  const clock = date(time);
  const day = date({ day: "numeric", month: "short" });
  const logTime = date({ day: "numeric", month: "short", ...time, second: "2-digit" });
  const medium = date({ day: "numeric", month: "short", year: "numeric" });
  // Tanggal YYYY-MM-DD dibaca sebagai UTC supaya tidak bergeser di zona waktu browser.
  const plain = (options: Intl.DateTimeFormatOptions) => {
    const f = date({ ...options, timeZone: "UTC" });
    return (ymd: string) => f.format(new Date(`${ymd}T00:00:00Z`));
  };
  const monthLong = plain({ month: "long" });
  const monthShort = plain({ month: "short" });
  const weekdayLong = plain({ weekday: "long" });
  const digits = date({ day: "numeric", timeZone: "UTC" });

  /** "09:00" dari backend; bahasa Indonesia memakai titik. */
  const clockText = (hhmm: string) => (locale === "id" ? hhmm.replace(":", ".") : hhmm);

  return {
    number: digitsOf,
    /** Rata-rata bintang, selalu satu angka di belakang koma. */
    rating: (n: number) => stars.format(n),
    /** Untuk sumbu grafik, misalnya 1,5 jt. */
    compact: (n: number) => compact.format(n),
    /** 0 sampai 100. */
    percent: (n: number) => percent.format(n / 100),
    /** Satuannya mengikuti total, supaya "terkirim / total" mudah dibandingkan. */
    fileSize: (bytes: number, total = bytes) => (total >= 1024 * 1024 ? megabyte.format(bytes / 1024 / 1024) : kilobyte.format(bytes / 1024)),
    money: (n: number, currency: Currency) => SYMBOL[currency] + digitsOf(n),
    dateTime: (iso: string) => dateTime.format(new Date(iso)),
    /** Tanggal lengkap dengan tahunnya, untuk jadwal yang bisa jauh dari hari ini. */
    fullTime: (iso: string) => fullTime.format(new Date(iso)),
    /** Jadwal di kota space, misalnya "Senin, 7 Januari pukul 09.00 WIB". Tidak bergantung pada zona waktu browser. */
    localTime: (iso: string | number, timeZone: string) => `${date({ weekday: "long", day: "numeric", month: "long", ...time, timeZone }).format(new Date(iso))} ${zoneLabel(timeZone)}`,
    /** Jam saja untuk hari ini, selain itu tanggal dan jam. */
    shortTime: (iso: string) => {
      const d = new Date(iso);
      return d.toDateString() === new Date().toDateString() ? clock.format(d) : `${day.format(d)}, ${clock.format(d)}`;
    },
    // CLDR menyingkatnya "md" dalam bahasa Indonesia; yang lazim dipakai "ms".
    milliseconds: (ms: number) => millisecond.format(ms).replace(/\bmd$/, "ms"),
    megabytes: (mb: number) => megabyte.format(mb),
    /** Dua satuan terbesar, misalnya "3 hari 4 jam". */
    duration: (seconds: number) => {
      const [d, h, m] = [Math.floor(seconds / 86400), Math.floor(seconds / 3600) % 24, Math.floor(seconds / 60) % 60];
      if (d) return `${unit(d, "day")} ${unit(h, "hour")}`;
      if (h) return `${unit(h, "hour")} ${unit(m, "minute")}`;
      return m ? unit(m, "minute") : unit(Math.floor(seconds), "second");
    },
    clock: (iso: string) => clock.format(new Date(iso)),
    /** Sampai detik, untuk log sistem. */
    logTime: (iso: string) => logTime.format(new Date(iso)),
    mediumDate: (iso: string) => medium.format(new Date(iso)),
    articleDate: (iso: string, timeZone?: string) => date({ day: "numeric", month: "long", year: "numeric", timeZone }).format(new Date(iso)),
    /** Nama hari; 0 = Minggu seperti di backend. 4 Januari 1970 adalah hari Minggu. */
    dayName: (dayOfWeek: number) => weekdayLong(`1970-01-${String(4 + dayOfWeek).padStart(2, "0")}`),
    /** 1 sampai 12. */
    monthName: (month: number) => monthLong(`1970-${String(month).padStart(2, "0")}-01`),
    /** "2026-12" menjadi "Des". */
    monthShort: (key: string) => monthShort(`${key}-01`),
    weekdayShort: plain({ weekday: "short" }),
    // Bahasa Jepang dan Mandarin menambahkan 日 di belakang angka; di lingkaran tanggal cukup angkanya.
    dayNumber: (ymd: string) => digits.formatToParts(new Date(`${ymd}T00:00:00Z`)).find((p) => p.type === "day")?.value ?? "",
    longDate: plain({ weekday: "long", day: "numeric", month: "long" }),
    pillDate: plain({ day: "numeric", month: "short", year: "numeric" }),
    clockText,
    range: (h: Pick<OperatingHours, "open_time" | "close_time">) => `${clockText(h.open_time)} – ${clockText(h.close_time)}`,
    /** Jam HH:MM di zona waktu space, apa pun zona waktu browser. */
    clockIn: (timeZone: string, iso: string) => clockText(new Date(iso).toLocaleTimeString("en-GB", { timeZone, hour: "2-digit", minute: "2-digit" })),
  };
}

export type Formats = ReturnType<typeof create>;

const cache = new Map<AppLocale, Formats>();

export function formats(locale: AppLocale): Formats {
  const found = cache.get(locale) ?? create(locale);
  cache.set(locale, found);
  return found;
}

/** Format tanggal, jam, dan harga dalam bahasa yang dipilih. */
export const useFormat = () => formats(useLocale());
