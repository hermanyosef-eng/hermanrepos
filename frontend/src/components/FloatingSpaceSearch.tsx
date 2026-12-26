"use client";

import { useEffect, useState, type FormEvent } from "react";
import { Calendar, Clock, MapPin, Search, Users } from "lucide-react";
import { useTranslations } from "next-intl";
import { dateIn } from "@/lib/hours";
import type { Category } from "@/lib/types";
import { CategoryPills } from "./CategoryPills";

export interface SpaceSearchParams {
  /** Slug kategori, atau "all". */
  category: string;
  query: string;
  /** YYYY-MM-DD waktu lokal, kosong berarti tanggal bebas. */
  date: string;
  duration: number;
  capacity: number;
}

export function FloatingSpaceSearch({
  categories,
  onSearch,
}: {
  categories: Category[];
  onSearch: (params: SpaceSearchParams) => void;
}) {
  const t = useTranslations();
  const [category, setCategory] = useState("all");
  const [query, setQuery] = useState("");
  const [date, setDate] = useState("");
  const [duration, setDuration] = useState(2); // default 2 jam per sesi
  const [capacity, setCapacity] = useState(5);
  // Booking paling cepat untuk besok. Diisi setelah mount karena zona waktu server bisa berbeda dari browser.
  const [earliest, setEarliest] = useState("");
  useEffect(() => setEarliest(dateIn(undefined, 1)), []);

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    onSearch({ category, query, date, duration, capacity });
  };

  return (
    <div className="w-full max-w-5xl mx-auto">
      {/* Category Pills di atas Floating Search Bar */}
      <CategoryPills
        categories={categories}
        value={category === "all" ? "" : category}
        onChange={(slug) => setCategory(slug || "all")}
        className="[justify-content:safe_center] px-1 md:flex-wrap md:overflow-visible"
      />

      {/* Floating Search Bar */}
      <form
        onSubmit={handleSubmit}
        className="flex flex-col md:flex-row items-stretch md:items-center gap-2 p-2.5 glass-panel md:rounded-full"
      >
        {/* Lokasi / Nama Space */}
        <div className="flex-1 flex items-center gap-2.5 px-3.5 py-2 rounded-2xl md:rounded-full hover:bg-zinc-900/[0.06] dark:hover:bg-white/10 focus-within:ring-2 focus-within:ring-brand transition">
          <MapPin strokeWidth={1.5} className="w-4 h-4 text-zinc-500 dark:text-zinc-400 shrink-0" />
          <div className="flex flex-col w-full">
            <label htmlFor="search-query" className="field-label">
              {t("search.location")}
            </label>
            <input
              id="search-query"
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t("search.locationPlaceholder")}
              className="bg-transparent text-sm text-zinc-900 dark:text-zinc-100 placeholder:text-zinc-500 dark:placeholder:text-zinc-400 outline-none w-full"
            />
          </div>
        </div>

        <div className="hidden md:block w-px h-8 bg-zinc-900/15 dark:bg-white/15" />

        {/* Tanggal */}
        <div className="flex items-center gap-2.5 px-3.5 py-2 rounded-2xl md:rounded-full hover:bg-zinc-900/[0.06] dark:hover:bg-white/10 focus-within:ring-2 focus-within:ring-brand transition">
          <Calendar strokeWidth={1.5} className="w-4 h-4 text-zinc-500 dark:text-zinc-400 shrink-0" />
          <div className="flex flex-col">
            <label htmlFor="search-date" className="field-label">
              {t("search.date")}
            </label>
            <input
              id="search-date"
              type="date"
              value={date}
              min={earliest}
              onChange={(e) => setDate(e.target.value)}
              className="bg-transparent text-sm text-zinc-900 dark:text-zinc-100 outline-none cursor-pointer"
            />
          </div>
        </div>

        <div className="hidden md:block w-px h-8 bg-zinc-900/15 dark:bg-white/15" />

        {/* Durasi (Jam per Sesi) */}
        <div className="flex items-center gap-2.5 px-3.5 py-2 rounded-2xl md:rounded-full hover:bg-zinc-900/[0.06] dark:hover:bg-white/10 focus-within:ring-2 focus-within:ring-brand transition">
          <Clock strokeWidth={1.5} className="w-4 h-4 text-zinc-500 dark:text-zinc-400 shrink-0" />
          <div className="flex flex-col">
            <label htmlFor="search-duration" className="field-label">
              {t("search.duration")}
            </label>
            <select
              id="search-duration"
              value={duration}
              onChange={(e) => setDuration(Number(e.target.value))}
              className="bg-transparent text-sm text-zinc-900 dark:text-zinc-100 outline-none cursor-pointer"
            >
              {[1, 2, 3, 4, 6, 8].map((hr) => (
                <option key={hr} value={hr} className="bg-white dark:bg-zinc-900">
                  {t("common.hours", { count: hr })}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="hidden md:block w-px h-8 bg-zinc-900/15 dark:bg-white/15" />

        {/* Kapasitas Orang */}
        <div className="flex items-center gap-2.5 px-3.5 py-2 rounded-2xl md:rounded-full hover:bg-zinc-900/[0.06] dark:hover:bg-white/10 focus-within:ring-2 focus-within:ring-brand transition">
          <Users strokeWidth={1.5} className="w-4 h-4 text-zinc-500 dark:text-zinc-400 shrink-0" />
          <div className="flex flex-col">
            <label htmlFor="search-capacity" className="field-label">
              {t("search.capacity")}
            </label>
            <select
              id="search-capacity"
              value={capacity}
              onChange={(e) => setCapacity(Number(e.target.value))}
              className="bg-transparent text-sm text-zinc-900 dark:text-zinc-100 outline-none cursor-pointer"
            >
              <option value={2} className="bg-white dark:bg-zinc-900">{t("search.range", { range: "1–2" })}</option>
              <option value={5} className="bg-white dark:bg-zinc-900">{t("search.range", { range: "3–5" })}</option>
              <option value={10} className="bg-white dark:bg-zinc-900">{t("search.range", { range: "6–10" })}</option>
              <option value={11} className="bg-white dark:bg-zinc-900">{t("search.range", { range: "10+" })}</option>
            </select>
          </div>
        </div>

        {/* Tombol Cari */}
        <button
          type="submit"
          className="flex items-center justify-center gap-2 px-6 py-3.5 rounded-full bg-brand hover:bg-brand-hover text-on-brand font-semibold text-sm transition-all duration-300 active:scale-[0.98] shrink-0 cursor-pointer"
        >
          <Search strokeWidth={1.5} className="w-4 h-4" />
          <span>{t("search.submit")}</span>
        </button>
      </form>
    </div>
  );
}
