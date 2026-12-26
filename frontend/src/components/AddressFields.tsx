import { Lock } from "lucide-react";
import { useTranslations } from "next-intl";
import { zoneOfProvince, type Country } from "@/lib/address";
import type { AddressField } from "@/lib/region-config";
import type { Space } from "@/lib/types";
import { CountrySelect } from "./CountrySelect";
import { useCountry, useRegionConfig } from "./RegionConfig";

interface Props {
  space?: Space;
  /** Terkunci ke negara akun pemiliknya. */
  country: Country;
  value: AddressValues;
  onChange: (name: AddressField["name"], value: string) => void;
}

export type AddressValues = Record<AddressField["name"], string>;

/** Space lama hanya punya kota, jadi kotanya mengisi kolom kabupaten. */
export const addressOf = (s?: Space): AddressValues => ({
  province_state: s?.province_state ?? "",
  regency_district: s?.regency_district || (s?.location_city ?? ""),
  subdistrict: s?.subdistrict ?? "",
  address: s?.address ?? "",
  postal_code: s?.postal_code ?? "",
  po_box: s?.po_box ?? "",
});

/** Zona waktu menurut provinsi atau state yang baru diisi; undefined kalau tidak ditentukan olehnya. */
export function timezoneFor(country: Country, fields: AddressField[], province: string): string | undefined {
  if (country === "ID") return zoneOfProvince(province);
  return fields.find((f) => f.name === "province_state")?.options?.find((o) => o.value === province)?.timezone;
}

/** Field, urutan, pilihan, dan format kode posnya dari konfigurasi negara; di sini hanya labelnya. */
export function AddressFields({ space: saved, country, value: values, onChange }: Props) {
  const t = useTranslations("spaces");
  const { fields } = useCountry(country).address;
  const single = useRegionConfig().countries.length === 1;
  const labels = {
    province_state: t(`address${country}.region`),
    regency_district: t(`address${country}.city`),
    subdistrict: t("subdistrict"),
    address: t(`address${country}.street`),
    postal_code: t(`address${country}.postal`),
    po_box: t("poBox"),
  } satisfies Record<AddressField["name"], string>;
  // Tanpa kecamatan jumlah field-nya ganjil, jadi alamat jalan mengisi satu baris penuh.
  const wideStreet = !fields.some((f) => f.name === "subdistrict");

  const control = ({ name, required, max_length, pattern, example, options }: AddressField) => {
    if (options) {
      return (
        <select
          name={name}
          required={required}
          value={values[name]}
          onChange={(e) => onChange(name, e.target.value)}
          className="glass-input"
        >
          <option value="" disabled>
            {t("chooseState")}
          </option>
          {options.map((o) => (
            <option key={o.value}>{o.value}</option>
          ))}
        </select>
      );
    }
    return (
      <input
        name={name}
        // Space yang didaftarkan sebelum alamat rinci ada tetap bisa diedit tanpa melengkapinya.
        required={required && (name === "address" || !saved || !!saved.province_state)}
        maxLength={max_length}
        value={values[name]}
        onChange={(e) => onChange(name, e.target.value)}
        className="glass-input"
        {...(pattern && { pattern, title: t("postalHint", { example: example ?? "" }), placeholder: example, inputMode: "numeric" as const, dir: "ltr" })}
      />
    );
  };

  return (
    <>
      <CountrySelect label={t("country")} value={country} className="sm:col-span-2">
        {!single && (
          <span className="flex items-start gap-2 rounded-2xl bg-sky-500/15 px-3 py-2 text-sm font-semibold text-sky-800 dark:text-sky-300">
            <Lock className="mt-0.5 size-4 shrink-0" strokeWidth={1.75} aria-hidden />
            {t("countryLocked", { country })}
          </span>
        )}
      </CountrySelect>
      <div className="grid grid-cols-1 items-end gap-4 sm:col-span-2 sm:grid-cols-2">
        {fields.map((f) => (
          <label key={f.name} className={`field ${f.name === "address" && wideStreet ? "sm:col-span-2" : ""}`}>
            {labels[f.name]}
            {control(f)}
          </label>
        ))}
      </div>
    </>
  );
}
