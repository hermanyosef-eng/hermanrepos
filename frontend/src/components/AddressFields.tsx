import { useLocale, useTranslations } from "next-intl";
import type { ComponentProps } from "react";
import { AU_STATES, COUNTRIES, isState, zoneOfProvince, type Country } from "@/lib/address";
import { zonesOf } from "@/lib/hours";
import type { Space } from "@/lib/types";

interface Props {
  space?: Space;
  country: Country;
  onCountry: (country: Country) => void;
  onTimezone: (timezone: string) => void;
}

const POSTAL = { ID: String.raw`\d{5}`, AU: String.raw`\d{4}`, JP: String.raw`〒?\s?\d{3}-?\d{4}` };
const POSTAL_EXAMPLE = { ID: "40132", AU: "2042", JP: "150-0001" };

/** Nama field sama untuk semua negara; label, pilihan, dan format kode posnya yang mengikuti negara. */
export function AddressFields({ space, country, onCountry, onTimezone }: Props) {
  const t = useTranslations("spaces");
  const names = new Intl.DisplayNames([useLocale()], { type: "region" });
  const saved = space?.country === country ? space : undefined;
  // Space yang didaftarkan sebelum alamat rinci ada tetap bisa diedit tanpa melengkapinya.
  const required = !saved || !!saved.province_state;

  const field = (name: keyof Space, label: string, props: ComponentProps<"input"> = {}) => (
    <label className="field">
      {label}
      <input name={name} required={required} maxLength={120} defaultValue={saved ? String(saved[name]) : ""} className="glass-input" {...props} />
    </label>
  );

  return (
    <>
      <label className="field sm:col-span-2">
        {t("country")}
        <select
          value={country}
          onChange={(e) => {
            const next = COUNTRIES.find((c) => c === e.target.value) ?? "ID";
            onCountry(next);
            onTimezone(zonesOf(next)[0].value);
          }}
          className="glass-input"
        >
          {COUNTRIES.map((c) => (
            <option key={c} value={c}>
              {names.of(c)}
            </option>
          ))}
        </select>
      </label>
      {/* key: isian negara sebelumnya tidak ikut terbawa ke format alamat yang lain. */}
      <div key={country} className="grid grid-cols-1 items-end gap-4 sm:col-span-2 sm:grid-cols-2">
        {country === "AU" ? (
          <label className="field">
            {t("addressAU.region")}
            <select
              name="province_state"
              required
              defaultValue={saved?.province_state ?? ""}
              onChange={(e) => isState(e.target.value) && onTimezone(AU_STATES[e.target.value])}
              className="glass-input"
            >
              <option value="" disabled>
                {t("chooseState")}
              </option>
              {Object.keys(AU_STATES).map((s) => (
                <option key={s}>{s}</option>
              ))}
            </select>
          </label>
        ) : (
          field("province_state", t(`address${country}.region`), country === "ID" ? { onChange: (e) => onTimezone(zoneOfProvince(e.target.value)) } : {})
        )}
        {field("regency_district", t(`address${country}.city`), saved && !saved.regency_district ? { defaultValue: saved.location_city } : {})}
        {country === "ID" && field("subdistrict", t("subdistrict"))}
        <div className={`grid ${country === "ID" ? "" : "sm:col-span-2"}`}>{field("address", t(`address${country}.street`), { required: true, maxLength: 500 })}</div>
        {field("postal_code", t(`address${country}.postal`), {
          pattern: POSTAL[country],
          title: t("postalHint", { example: POSTAL_EXAMPLE[country] }),
          placeholder: POSTAL_EXAMPLE[country],
          inputMode: "numeric",
          maxLength: 12,
          dir: "ltr",
        })}
        {field("po_box", t("poBox"), { required: false, maxLength: 64 })}
      </div>
    </>
  );
}
