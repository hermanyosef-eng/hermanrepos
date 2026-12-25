"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "@/lib/api";
import { parseMapsUrl, parsePair, parsePoint, toLocation, type LocationText, type Point } from "@/lib/maps";
import type { Space } from "@/lib/types";
import { FormError } from "./FormError";
import { MapEmbed } from "./MapEmbed";

export const EMPTY_LOCATION: LocationText = { latitude: "", longitude: "", google_maps_url: "" };

const NUMBER_PATTERN = String.raw`\s*-?\d{1,3}(\.\d+)?\s*`;

/** Koordinat dan tautan Google Maps dengan preview peta. Semuanya opsional. */
export function LocationFields({ value, onChange }: { value: LocationText; onChange: (v: LocationText) => void }) {
  const t = useTranslations("spaces");
  const point = parsePoint(value);
  const preview = useSettled(point);
  const filled = !!(value.latitude.trim() || value.longitude.trim());

  function setCoordinate(key: "latitude" | "longitude", text: string) {
    // Google Maps menyalin koordinat sebagai pasangan, jadi menempelnya di salah satu kolom mengisi keduanya.
    const pair = parsePair(text);
    onChange(pair ? { ...value, latitude: String(pair.lat), longitude: String(pair.lng) } : { ...value, [key]: text });
  }

  function setUrl(google_maps_url: string) {
    const found = parseMapsUrl(google_maps_url);
    onChange(found && !filled ? { latitude: String(found.lat), longitude: String(found.lng), google_maps_url } : { ...value, google_maps_url });
  }

  return (
    <fieldset className="grid gap-4 sm:grid-cols-2">
      <legend className="field-label mb-2">{t("mapLocation")}</legend>
      <label className="field">
        {t("latitude")}
        <input
          value={value.latitude}
          onChange={(e) => setCoordinate("latitude", e.target.value)}
          required={filled}
          pattern={NUMBER_PATTERN}
          dir="ltr"
          title={t("decimalHint", { example: "-6.2615" })}
          placeholder="-6.2615"
          className="glass-input"
        />
      </label>
      <label className="field">
        {t("longitude")}
        <input
          value={value.longitude}
          onChange={(e) => setCoordinate("longitude", e.target.value)}
          required={filled}
          pattern={NUMBER_PATTERN}
          dir="ltr"
          title={t("decimalHint", { example: "106.8106" })}
          placeholder="106.8106"
          className="glass-input"
        />
      </label>
      <label className="field sm:col-span-2">
        {t("mapsUrl")}
        <input
          type="url"
          dir="ltr"
          value={value.google_maps_url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="https://maps.app.goo.gl/..."
          className="glass-input"
        />
        <span className="field-hint">{t("mapsHint")}</span>
      </label>
      {preview && (
        <div className="sm:col-span-2">
          <MapEmbed point={preview} title={t("mapPreview")} />
        </div>
      )}
      {filled && !point && <p className="text-sm sm:col-span-2">{t("mapWaiting")}</p>}
    </fieldset>
  );
}

/** Menunda perubahan sampai ketikan berhenti, supaya peta tidak dimuat ulang di setiap angka. */
function useSettled(point: Point | null): Point | null {
  const [settled, setSettled] = useState(point);
  const lat = point?.lat;
  const lng = point?.lng;
  useEffect(() => {
    const timer = setTimeout(() => setSettled(lat === undefined || lng === undefined ? null : { lat, lng }), 500);
    return () => clearTimeout(timer);
  }, [lat, lng]);
  return settled;
}

interface FormProps {
  space: Space;
  path: string;
  token: string;
  onSaved: () => Promise<void>;
}

/** Formulir lokasi untuk space yang sudah ada, dipakai pemilik dan admin. */
export function LocationForm({ space, path, token, onSaved }: FormProps) {
  const t = useTranslations("spaces");
  const [value, setValue] = useState<LocationText>({
    latitude: space.latitude?.toString() ?? "",
    longitude: space.longitude?.toString() ?? "",
    google_maps_url: space.google_maps_url,
  });
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await api(path, { method: "PUT", token, body: toLocation(value) });
      await onSaved();
    } catch (err) {
      setError(toApiError(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} className="grid gap-4">
      <LocationFields value={value} onChange={setValue} />
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy}>
        {t("saveLocation")}
      </button>
    </form>
  );
}
