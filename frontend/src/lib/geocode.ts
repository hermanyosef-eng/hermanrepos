import type { Country } from "./address";
import { mapsUrl, type Point } from "./maps";

/** Bagian alamat yang bisa diisi dari peta. Kosong berarti tidak ditemukan di titik itu. */
export interface MapAddress {
  address: string;
  province_state: string;
  regency_district: string;
  subdistrict: string;
  postal_code: string;
}

export interface Found {
  point: Point;
  /** Kode ISO negara titik itu, misalnya "ID". */
  country: string;
  address: MapAddress;
}

export interface Suggestion {
  id: string;
  title: string;
  detail: string;
  resolve: () => Promise<Found>;
}

export interface Geocoder {
  /** true kalau boleh memberi saran sambil mengetik. */
  live: boolean;
  search: (query: string, country: Country) => Promise<Suggestion[]>;
  /** null kalau tidak ada alamat di titik itu, misalnya di tengah laut. */
  reverse: (point: Point, country: Country) => Promise<Found | null>;
}

/** Pusat peta sebelum ada pin. */
export const CENTER: Record<Country, Point> = {
  ID: { lat: -6.2088, lng: 106.8456 },
  AU: { lat: -33.8688, lng: 151.2093 },
  JP: { lat: 35.6812, lng: 139.7671 },
  MY: { lat: 3.139, lng: 101.6869 },
  SG: { lat: 1.2903, lng: 103.8519 },
};

/** Alamat disimpan dalam bahasa negaranya, apa pun bahasa tampilan owner. */
export const ADDRESS_LANGUAGE: Record<Country, string> = { ID: "id", AU: "en", JP: "ja", MY: "ms", SG: "en" };

/** Enam desimal kira-kira 10 cm. */
export const roundPoint = ({ lat, lng }: Point): Point => ({ lat: Number(lat.toFixed(6)), lng: Number(lng.toFixed(6)) });

export const locationOf = (point: Point) => ({ latitude: point.lat, longitude: point.lng, google_maps_url: mapsUrl(point) });

/** Nama resminya berbeda di tiap sumber; di formulir selalu ditulis pendek. */
const provinceName = (name: string) => (/ibu\s?kota jakarta|^jakarta$/i.test(name) ? "DKI Jakarta" : name);
/** Nama negara bagian Malaysia disamakan dengan pilihan di formulir. */
const malaysianState = (name: string) =>
  name.replace(/^(federal territory of|wilayah persekutuan)\s+/i, "").replace(/^penang$/i, "Pulau Pinang").replace(/^malacca$/i, "Melaka");
const join = (separator: string, ...parts: (string | undefined)[]) => parts.filter(Boolean).join(separator);

// ---------- OpenStreetMap (Nominatim) ----------

export interface NominatimPlace {
  place_id: number;
  lat: string;
  lon: string;
  name?: string;
  display_name: string;
  address: Record<string, string>;
}

/** Kunci wilayah administratif. Nilai di kunci lain (jalan, nama gedung) bukan kecamatan atau kelurahan. */
const AREA_KEYS = new Set(["suburb", "district", "city_district", "village", "municipality", "town", "city", "county", "region", "hamlet", "neighbourhood", "quarter", "subdistrict", "administrative"]);

/**
 * Kunci kecamatan dan kabupaten di Nominatim berbeda-beda per kota, dan kadang kecamatannya hanya ada di display_name. Urutan
 * display_name selalu sama (kelurahan, kecamatan, kabupaten/kota, provinsi), jadi posisinya yang dipakai.
 */
function indonesian(place: NominatimPlace): MapAddress {
  const a = place.address;
  const parts = place.display_name.split(", ").filter((p) => p !== a.country && p !== a.postcode);
  const province = a.state ? parts.lastIndexOf(a.state) : parts.length - 1;
  const area = (value: string | undefined) => {
    if (!value || /^R[TW]\b/i.test(value) || value === a.road) return "";
    const keys = Object.keys(a).filter((k) => a[k] === value);
    return keys.length ? (keys.some((k) => AREA_KEYS.has(k)) ? value : "") : value === place.name ? "" : value;
  };
  const village = area(parts[province - 3]);
  return {
    address: join(", ", join(" No. ", a.road, a.road && a.house_number), village),
    province_state: provinceName(a.state ?? (a["ISO3166-2-lvl4"] === "ID-JK" ? "DKI Jakarta" : (parts[province] ?? ""))),
    regency_district: area(parts[province - 1]),
    subdistrict: area(parts[province - 2]),
    postal_code: a.postcode ?? "",
  };
}

function japanese(a: Record<string, string>): MapAddress {
  const isWard = (v?: string) => !!v && v.endsWith("区");
  const city = join("", a.county, a.city ?? a.town ?? a.village);
  const ward = isWard(city) ? "" : [a.suburb, a.administrative, a.city_district].find(isWard);
  const area = [a.neighbourhood, a.administrative, a.quarter, a.suburb].find((v) => v && !isWard(v));
  return {
    address: join("", area, a.house_number),
    // Nominatim tidak mengirim nama prefektur untuk Tokyo.
    province_state: a.province ?? a.state ?? (a["ISO3166-2-lvl4"] === "JP-13" ? "東京都" : ""),
    regency_district: join("", city, ward),
    subdistrict: "",
    postal_code: a.postcode ?? "",
  };
}

export function parseNominatim(place: NominatimPlace): Found {
  const a = place.address;
  const country = (a.country_code ?? "").toUpperCase();
  const address =
    country === "ID"
      ? indonesian(place)
      : country === "JP"
        ? japanese(a)
        : {
            address: join(" ", a.house_number, a.road),
            // Pilihan state di formulir memakai singkatan, misalnya NSW.
            province_state: country === "MY" ? malaysianState(a.state ?? "") : (a["ISO3166-2-lvl4"]?.split("-")[1] ?? ""),
            regency_district: a.suburb ?? a.town ?? a.village ?? a.city ?? "",
            subdistrict: "",
            postal_code: a.postcode ?? "",
          };
  return { point: roundPoint({ lat: Number(place.lat), lng: Number(place.lon) }), country, address };
}

const NOMINATIM = "https://nominatim.openstreetmap.org";
const GAP_MS = 1100;
let turn: Promise<unknown> = Promise.resolve();
const answers = new Map<string, unknown>();

/** Aturan Nominatim: paling banyak satu request per detik, dan jawaban yang sama tidak diminta ulang. */
async function nominatim(path: string, params: Record<string, string>): Promise<unknown> {
  const url = `${NOMINATIM}/${path}?${new URLSearchParams({ format: "jsonv2", addressdetails: "1", ...params })}`;
  if (answers.has(url)) return answers.get(url);
  const request = turn.then(async () => {
    const res = await fetch(url, { signal: AbortSignal.timeout(10_000) });
    if (!res.ok) throw new Error(`Nominatim membalas ${res.status}`);
    const data: unknown = await res.json();
    answers.set(url, data);
    return data;
  });
  turn = request.catch(() => undefined).then(() => new Promise((done) => setTimeout(done, GAP_MS)));
  return request;
}

export const osmGeocoder: Geocoder = {
  live: false, // Nominatim melarang saran sambil mengetik.
  async search(query, country) {
    const places = (await nominatim("search", { q: query, limit: "5", countrycodes: country.toLowerCase(), "accept-language": ADDRESS_LANGUAGE[country] })) as NominatimPlace[];
    return places.map((p) => {
      const [first, ...rest] = p.display_name.split(", ");
      return { id: String(p.place_id), title: p.name || first, detail: rest.join(", "), resolve: async () => parseNominatim(p) };
    });
  },
  async reverse(point, country) {
    const place = (await nominatim("reverse", { lat: String(point.lat), lon: String(point.lng), "accept-language": ADDRESS_LANGUAGE[country] })) as NominatimPlace | { error: string };
    // Titiknya tetap yang dipilih owner, bukan titik jalan terdekat.
    return "error" in place ? null : { ...parseNominatim(place), point };
  },
};

// ---------- Google Maps ----------

export interface GoogleComponent {
  long: string;
  short: string;
  types: string[];
}

export function parseGoogle(components: GoogleComponent[]): Omit<Found, "point"> {
  const find = (type: string) => components.find((c) => c.types.includes(type));
  const long = (...types: string[]) => types.map((type) => find(type)?.long).find(Boolean) ?? "";
  const country = find("country")?.short ?? "";
  const base = { subdistrict: "", postal_code: long("postal_code") };
  if (country === "ID") {
    const road = join(" No. ", long("route"), long("route") && long("street_number"));
    return {
      country,
      address: {
        ...base,
        address: join(", ", road, long("administrative_area_level_4")),
        province_state: provinceName(long("administrative_area_level_1")),
        regency_district: long("administrative_area_level_2"),
        subdistrict: long("administrative_area_level_3").replace(/^kec(amatan|\.)\s+/i, ""),
      },
    };
  }
  if (country === "JP") {
    const block = join("-", long("sublocality_level_4"), long("premise"));
    const city = long("locality");
    return {
      country,
      address: {
        ...base,
        address: join("", long("sublocality_level_2"), long("sublocality_level_3"), block),
        province_state: long("administrative_area_level_1"),
        regency_district: join("", city, city.endsWith("区") ? "" : long("sublocality_level_1")),
      },
    };
  }
  return {
    country,
    address: {
      ...base,
      address: join(" ", join("/", long("subpremise"), long("street_number")), long("route")),
      province_state: country === "MY" ? malaysianState(long("administrative_area_level_1")) : (find("administrative_area_level_1")?.short ?? ""),
      regency_district: long("locality", "sublocality"),
    },
  };
}

let session: google.maps.places.AutocompleteSessionToken | undefined;

/** Hanya dipakai setelah peta Google dimuat, karena librarynya datang dari skrip yang sama. */
export const googleGeocoder: Geocoder = {
  live: true,
  async search(query, country) {
    const { AutocompleteSessionToken, AutocompleteSuggestion } = (await google.maps.importLibrary("places")) as google.maps.PlacesLibrary;
    session ??= new AutocompleteSessionToken(); // Satu sesi pencarian ditagih sekali.
    const { suggestions } = await AutocompleteSuggestion.fetchAutocompleteSuggestions({
      input: query,
      includedRegionCodes: [country.toLowerCase()],
      language: ADDRESS_LANGUAGE[country],
      sessionToken: session,
    });
    return suggestions.flatMap(({ placePrediction: p }) =>
      p
        ? {
            id: p.placeId,
            title: p.mainText?.text ?? p.text.text,
            detail: p.secondaryText?.text ?? "",
            resolve: async () => {
              const { place } = await p.toPlace().fetchFields({ fields: ["location", "addressComponents"] });
              session = undefined;
              if (!place.location) throw new Error("Tempat tanpa koordinat");
              const parts = (place.addressComponents ?? []).map((c) => ({ long: c.longText ?? "", short: c.shortText ?? "", types: c.types }));
              return { ...parseGoogle(parts), point: roundPoint(place.location.toJSON()) };
            },
          }
        : [],
    );
  },
  async reverse(point, country) {
    const { Geocoder: Client } = (await google.maps.importLibrary("geocoding")) as google.maps.GeocodingLibrary;
    const { results } = await new Client().geocode({ location: point, language: ADDRESS_LANGUAGE[country] }).catch((err: { code?: string }) => {
      if (err.code === "ZERO_RESULTS") return { results: [] };
      throw err;
    });
    const best = results.find((r) => !r.types.includes("plus_code"));
    if (!best) return null;
    return { ...parseGoogle(best.address_components.map((c) => ({ long: c.long_name, short: c.short_name, types: c.types }))), point };
  },
};
