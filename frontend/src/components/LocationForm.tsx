"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import type { Space } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { FormError } from "./FormError";
import { LocationMapPicker, type LocationValue } from "./LocationMapPicker";

interface Props {
  space: Space;
  path: string;
  onSaved: () => Promise<void>;
}

/** Mengubah titik space yang sudah ada tanpa membuka formulir lengkapnya, dipakai pemilik dan admin. Alamat tertulisnya tidak berubah. */
export function LocationForm({ space, path, onSaved }: Props) {
  const t = useTranslations("spaces");
  const [value, setValue] = useState<LocationValue>({ latitude: space.latitude, longitude: space.longitude, google_maps_url: space.google_maps_url });
  const { error, busy, run } = useSubmit(() => undefined);

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      await api(path, { method: "PUT", body: value });
      await onSaved();
      return "";
    });
  }

  return (
    <form onSubmit={submit} className="grid grid-cols-1 gap-4">
      <LocationMapPicker
        country={space.country}
        value={value}
        onLocationChange={({ latitude, longitude, google_maps_url }) => setValue({ latitude, longitude, google_maps_url })}
      />
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy}>
        {t("saveLocation")}
      </button>
    </form>
  );
}
