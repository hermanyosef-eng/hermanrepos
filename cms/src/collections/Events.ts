import type { CollectionConfig } from "payload";
import { schedule, ZONES } from "../schedule.ts";
import { details, slug } from "./fields.ts";

const zone = { defaultTimezone: "Asia/Jakarta", supportedTimezones: ZONES.map(({ label, value }) => ({ label, value })) };
const picker = { date: { pickerAppearance: "dayAndTime" as const, displayFormat: "d MMM yyyy HH:mm", timeFormat: "HH:mm" } };
const hidden = { type: "date" as const, index: true, admin: { hidden: true } };

export const Events: CollectionConfig = {
  slug: "events",
  labels: { singular: "Event", plural: "Event" },
  admin: { useAsTitle: "title", defaultColumns: ["title", "start", "venue", "pinned", "_status"] },
  versions: { drafts: true, maxPerDoc: 10 },
  hooks: {
    beforeChange: [
      // Draf boleh disimpan tanpa jadwal.
      ({ data, originalDoc }) => {
        const doc = { ...originalDoc, ...data };
        return doc.start ? { ...data, ...schedule(doc.start, doc.end, doc.start_tz || "Asia/Jakarta") } : data;
      },
    ],
  },
  fields: [
    { name: "title", type: "text", required: true, label: "Judul" },
    slug,
    { name: "pinned", type: "checkbox", defaultValue: false, label: "Sematkan di urutan teratas", admin: { position: "sidebar" } },
    { name: "start", type: "date", required: true, label: "Mulai", timezone: zone, admin: picker },
    { name: "end", type: "date", label: "Selesai", timezone: zone, admin: { ...picker, description: "Event hilang dari website sehari setelah tanggal ini." } },
    ...details,
    { name: "venue", type: "text", label: "Alamat atau ruangan" },
    { name: "spaceSlug", type: "text", label: "Slug space (opsional)", admin: { description: 'Bagian terakhir alamat halaman space, untuk tombol "Lihat space".' } },
    {
      name: "link",
      type: "text",
      label: "Link pendaftaran atau tiket (opsional)",
      validate: (value: string | null | undefined) => !value || (URL.canParse(value) && new URL(value).protocol === "https:") || "Hanya alamat https",
    },
    { name: "poster", type: "upload", relationTo: "media", label: "Foto utama (poster)" },
    { name: "excerpt", type: "textarea", label: "Ringkasan", maxLength: 200 },
    { name: "content", type: "richText", label: "Deskripsi" },
    { name: "dayFrom", ...hidden },
    { name: "dayTo", ...hidden },
    { name: "expiresAt", ...hidden },
  ],
};
