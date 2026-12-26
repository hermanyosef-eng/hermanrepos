import { Lock } from "lucide-react";
import { useTranslations } from "next-intl";
import type { ComponentProps } from "react";
import { AU_STATES, isState, zoneOfProvince, type Country } from "@/lib/address";
import type { Space } from "@/lib/types";
import { CountrySelect } from "./CountrySelect";

interface Props {
  space?: Space;
  /** Terkunci ke negara akun pemiliknya. */
  country: Country;
  onTimezone: (timezone: string) => void;
}

const POSTAL = { ID: String.raw`\d{5}`, AU: String.raw`\d{4}`, JP: String.raw`〒?\s?\d{3}-?\d{4}` };
const POSTAL_EXAMPLE = { ID: "40132", AU: "2042", JP: "150-0001" };

/** Nama field sama untuk semua negara; label, pilihan, dan format kode posnya yang mengikuti negara. */
export function AddressFields({ space: saved, country, onTimezone }: Props) {
  const t = useTranslations("spaces");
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
      <CountrySelect label={t("country")} value={country} className="sm:col-span-2">
        <span className="flex items-start gap-2 rounded-2xl bg-sky-500/15 px-3 py-2 text-sm font-semibold text-sky-800 dark:text-sky-300">
          <Lock className="mt-0.5 size-4 shrink-0" strokeWidth={1.75} aria-hidden />
          {t("countryLocked", { country })}
        </span>
      </CountrySelect>
      <div className="grid grid-cols-1 items-end gap-4 sm:col-span-2 sm:grid-cols-2">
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
