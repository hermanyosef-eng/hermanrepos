"use client";

import { ExternalLink, LoaderCircle, LocateFixed, RotateCcw, Search } from "lucide-react";
import dynamic from "next/dynamic";
import { useCallback, useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { CENTER, googleGeocoder, locationOf, osmGeocoder, roundPoint, type Found, type MapAddress, type Suggestion } from "@/lib/geocode";
import { mapsUrl, parseMapsUrl, parsePair, spacePoint, type Point } from "@/lib/maps";
import type { Space } from "@/lib/types";

const loading = () => <div className="size-full bg-zinc-900/[0.05] dark:bg-white/10" />;
const OsmMap = dynamic(() => import("./map/OsmMap"), { ssr: false, loading });
const GoogleMap = dynamic(() => import("./map/GoogleMap"), { ssr: false, loading });

export type LocationValue = Pick<Space, "latitude" | "longitude" | "google_maps_url">;

/** Koordinat selalu ada; bagian alamat hanya ada kalau alamat di titik itu ditemukan. */
export type LocationChange = LocationValue & Partial<MapAddress>;

interface Props {
  country: Country;
  value: LocationValue;
  onLocationChange: (change: LocationChange) => void;
  /** Formulirnya punya kolom alamat yang diisi dari peta. */
  fillsAddress?: boolean;
}

type Notice = "filled" | "noAddress" | "failed" | "outside" | "notFound" | "searchFailed" | "denied" | "unavailable";
const PROBLEMS: readonly Notice[] = ["outside", "searchFailed", "denied", "unavailable", "failed"];
const SMALL = "btn-quiet min-h-11 gap-2 px-4 py-2 text-sm";

/** Pemilih titik lokasi: cari tempat, klik peta, geser pin, atau pakai lokasi perangkat. */
export function LocationMapPicker({ country, value, onLocationChange, fillsAddress = false }: Props) {
  const t = useTranslations("mapPicker");
  const countryName = new Intl.DisplayNames([useLocale()], { type: "region" }).of(country) ?? country;
  const id = useId();
  const apiKey = process.env.NEXT_PUBLIC_GOOGLE_MAPS_API_KEY;
  const [googleFailed, setGoogleFailed] = useState(false);
  const google = !!apiKey && !googleFailed;
  const geocoder = google ? googleGeocoder : osmGeocoder;
  const [initial] = useState(value);
  const point = spacePoint(value);
  const [focus, setFocus] = useState<Point | null>(null);
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Suggestion[]>([]);
  const [active, setActive] = useState(-1);
  const [busy, setBusy] = useState<"search" | "address" | "locate" | null>(null);
  const [notice, setNotice] = useState<Notice | null>(null);
  // Jawaban untuk pin atau pencarian yang sudah diganti diabaikan.
  const latest = useRef(0);
  // Titik terakhir yang boleh dipakai kalau pin berikutnya ternyata di luar negara.
  const trusted = useRef(value);
  const typing = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(
    () => () => {
      latest.current++;
      clearTimeout(typing.current);
    },
    [],
  );
  const onFail = useCallback(() => setGoogleFailed(true), []);

  function begin(what: typeof busy) {
    clearTimeout(typing.current);
    setBusy(what);
    setNotice(null);
    const turn = ++latest.current;
    return () => turn === latest.current;
  }
  function end(result: Notice | null) {
    setBusy(null);
    setNotice(result);
  }
  function closeResults() {
    setResults([]);
    setActive(-1);
  }

  function apply(found: Found) {
    trusted.current = locationOf(found.point);
    onLocationChange({ ...trusted.current, ...found.address });
    end(fillsAddress ? (found.address.address ? "filled" : "noAddress") : null);
  }

  /** Koordinatnya langsung tersimpan, alamatnya menyusul. Titik di luar negara space dibatalkan. */
  async function drop(next: Point, move = false) {
    const current = begin("address");
    closeResults();
    onLocationChange(locationOf(next));
    if (move) setFocus({ ...next });
    try {
      const found = await geocoder.reverse(next, country);
      if (!current()) return;
      if (!found) {
        trusted.current = locationOf(next);
        return end(fillsAddress ? "noAddress" : null);
      }
      if (found.country !== country) {
        onLocationChange(trusted.current);
        setFocus({ ...(spacePoint(trusted.current) ?? CENTER[country]) });
        return end("outside");
      }
      apply(found);
    } catch {
      if (!current()) return;
      trusted.current = locationOf(next);
      end(fillsAddress ? "failed" : null);
    }
  }

  async function choose(s: Suggestion) {
    const current = begin("address");
    closeResults();
    setQuery(s.title);
    try {
      const found = await s.resolve();
      if (!current()) return;
      if (found.country !== country) return end("outside");
      setFocus({ ...found.point });
      apply(found);
    } catch {
      if (current()) end("searchFailed");
    }
  }

  async function search(text: string) {
    const q = text.trim();
    if (q.length < 3) return;
    const pasted = parsePair(q) ?? parseMapsUrl(q);
    if (pasted) return drop(roundPoint(pasted), true);
    const current = begin("search");
    try {
      const list = await geocoder.search(q, country);
      if (!current()) return;
      setResults(list);
      setActive(-1);
      end(list.length ? null : "notFound");
    } catch {
      if (current()) end("searchFailed");
    }
  }

  function type(text: string) {
    setQuery(text);
    closeResults();
    clearTimeout(typing.current);
    if (geocoder.live) typing.current = setTimeout(() => void search(text), 300);
  }

  function onKey(e: KeyboardEvent) {
    if (e.nativeEvent.isComposing) return; // Enter saat memilih huruf Jepang atau Mandarin.
    if (e.key === "Enter") {
      e.preventDefault(); // Jangan sampai mengirim formulir space.
      if (results[active]) void choose(results[active]);
      else void search(query);
    } else if (results.length && (e.key === "ArrowDown" || e.key === "ArrowUp")) {
      e.preventDefault();
      setActive((i) => (e.key === "ArrowDown" ? (i + 1) % results.length : (i <= 0 ? results.length : i) - 1));
    } else if (e.key === "Escape" && results.length) {
      e.preventDefault(); // Di dalam modal, Escape pertama hanya menutup daftar.
      e.stopPropagation();
      closeResults();
    }
  }

  function locate() {
    const current = begin("locate");
    closeResults();
    if (!navigator.geolocation) return end("unavailable");
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => current() && void drop(roundPoint({ lat: coords.latitude, lng: coords.longitude }), true),
      (err) => current() && end(err.code === 1 ? "denied" : "unavailable"),
      { enableHighAccuracy: true, timeout: 10_000 },
    );
  }

  function reset() {
    begin(null);
    closeResults();
    setQuery("");
    trusted.current = initial;
    onLocationChange(initial);
    setFocus({ ...(spacePoint(initial) ?? CENTER[country]) });
  }

  const map = {
    center: CENTER[country],
    point,
    focus,
    labels: { pin: t("pin"), zoomIn: t("zoomIn"), zoomOut: t("zoomOut") },
    onPick: (p: Point) => void drop(p),
  };
  const moved = value.latitude !== initial.latitude || value.longitude !== initial.longitude;
  return (
    <div role="group" aria-label={t("title")} className="grid min-w-0 gap-3">
      <div className="flex flex-wrap gap-2">
        <div
          className="relative min-w-0 flex-1 basis-64"
          onBlur={(e) => {
            if (!e.currentTarget.contains(e.relatedTarget)) closeResults();
          }}
        >
          <input
            type="text"
            role="combobox"
            enterKeyHint="search"
            autoComplete="off"
            aria-label={t("search")}
            aria-expanded={results.length > 0}
            aria-controls={`${id}-list`}
            aria-activedescendant={active >= 0 ? `${id}-${active}` : undefined}
            placeholder={t("placeholder")}
            value={query}
            maxLength={300}
            onChange={(e) => type(e.target.value)}
            onKeyDown={onKey}
            className="glass-input pe-14 [unicode-bidi:plaintext]"
          />
          <button
            type="button"
            aria-label={t("searchButton")}
            onClick={() => void search(query)}
            className="absolute inset-y-0 end-1 my-auto grid size-11 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
          >
            {busy === "search" ? <LoaderCircle className="size-5 animate-spin" strokeWidth={1.75} aria-hidden /> : <Search className="size-5" strokeWidth={1.75} aria-hidden />}
          </button>
          <ul
            id={`${id}-list`}
            role="listbox"
            aria-label={t("results")}
            hidden={results.length === 0}
            className="glass-panel absolute inset-x-0 top-full z-20 mt-2 max-h-72 overflow-y-auto rounded-3xl bg-white/95 p-2 dark:bg-zinc-900/95"
          >
            {results.map((s, i) => (
              <li
                key={s.id}
                id={`${id}-${i}`}
                role="option"
                aria-selected={i === active}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => void choose(s)}
                className="cursor-pointer rounded-2xl px-4 py-2.5 transition-all duration-300 hover:bg-zinc-900/[0.07] aria-selected:bg-zinc-900/[0.07] dark:hover:bg-white/10 dark:aria-selected:bg-white/10"
              >
                <bdi className="block font-semibold">{s.title}</bdi>
                <bdi className="block text-sm text-zinc-600 dark:text-zinc-300">{s.detail}</bdi>
              </li>
            ))}
          </ul>
        </div>
        <button type="button" className={SMALL} disabled={busy === "locate"} onClick={locate}>
          <LocateFixed className="size-4.5" strokeWidth={1.75} aria-hidden />
          {t("locate")}
        </button>
      </div>
      {/* isolate: lapisan peta punya z-index besar yang tidak boleh menutupi top bar. */}
      <div className="isolate h-[280px] overflow-hidden rounded-[24px] sm:h-[320px]">
        {google ? <GoogleMap apiKey={apiKey} onFail={onFail} {...map} /> : <OsmMap {...map} />}
      </div>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm">
          {point ? (
            <>
              <span className="sr-only">{t("coordinates")} </span>
              <bdi dir="ltr" className="font-semibold tabular-nums">
                {point.lat}, {point.lng}
              </bdi>
            </>
          ) : (
            t("noPin")
          )}
        </p>
        <div className="flex flex-wrap gap-2">
          <button type="button" className={SMALL} disabled={!moved} onClick={reset}>
            <RotateCcw className="size-4" strokeWidth={1.75} aria-hidden />
            {t("reset")}
          </button>
          {point && (
            <a href={mapsUrl(point)} target="_blank" rel="noopener noreferrer" className={SMALL}>
              <ExternalLink className="size-4" strokeWidth={1.75} aria-hidden />
              {t("open")}
            </a>
          )}
        </div>
      </div>
      <p role="status" className={`text-sm ${notice && PROBLEMS.includes(notice) ? "font-semibold text-amber-800 dark:text-amber-300" : "text-zinc-600 dark:text-zinc-300"}`}>
        {busy ? t(`busy-${busy}`) : notice ? t(notice, { country: countryName }) : t(fillsAddress ? "hint" : "hintPin")}
      </p>
    </div>
  );
}
