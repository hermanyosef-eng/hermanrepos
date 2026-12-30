import type { Field } from "payload";
import { slugify } from "../schedule.ts";

export const slug: Field = {
  name: "slug",
  type: "text",
  unique: true,
  index: true,
  admin: { position: "sidebar", description: "Bagian terakhir alamat halaman. Kosongkan untuk dibuat dari judul." },
  hooks: { beforeValidate: [({ value, data }) => slugify(String(value || data?.title || ""))] },
};

/** ID video dari alamat YouTube (watch, youtu.be, shorts, embed, live), atau "" kalau bukan. */
export const youtubeId = (url: string) => /^https:\/\/(?:(?:www\.|m\.)?youtube\.com\/(?:watch\?(?:[^#]*&)?v=|shorts\/|embed\/|live\/)|youtu\.be\/)([\w-]{11})(?![\w-])/.exec(url.trim())?.[1] ?? "";

/** Isian yang sama di artikel dan event. */
export const details: Field[] = [
  { name: "spaceName", type: "text", label: "Nama space" },
  { name: "city", type: "text", label: "Kota" },
  { name: "photos", type: "upload", relationTo: "media", hasMany: true, label: "Foto tambahan" },
  {
    name: "youtube",
    type: "text",
    label: "Video YouTube",
    validate: (value: string | null | undefined) => !value || !!youtubeId(value) || "Isi alamat video YouTube, misalnya https://youtu.be/…",
  },
];
