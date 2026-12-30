import type { CollectionConfig } from "payload";
import { details, slug } from "./fields.ts";

export const Posts: CollectionConfig = {
  slug: "posts",
  labels: { singular: "Artikel", plural: "Artikel" },
  admin: { useAsTitle: "title", defaultColumns: ["title", "category", "_status", "publishedAt"] },
  versions: { drafts: true, maxPerDoc: 10 },
  fields: [
    { name: "title", type: "text", required: true, label: "Judul" },
    slug,
    {
      name: "category",
      type: "select",
      required: true,
      defaultValue: "artikel",
      label: "Kategori",
      options: [
        { label: "Artikel", value: "artikel" },
        { label: "Pemberitahuan", value: "pemberitahuan" },
      ],
    },
    { name: "publishedAt", type: "date", label: "Tanggal terbit", admin: { position: "sidebar" }, hooks: { beforeChange: [({ value }) => value || new Date().toISOString()] } },
    { name: "cover", type: "upload", relationTo: "media", label: "Foto utama" },
    ...details,
    { name: "excerpt", type: "textarea", label: "Ringkasan", maxLength: 200 },
    { name: "content", type: "richText", label: "Deskripsi" },
  ],
};
