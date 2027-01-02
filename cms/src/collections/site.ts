import type { CollectionConfig, Field } from "payload";

// Halaman situs, FAQ, dan lowongan. Tiap bahasa satu baris, sama seperti data asalnya di space-service.
export const LOCALES = ["id", "en", "ms", "zh", "zh-TW", "ja", "ar", "de", "fr"] as const;
export const PAGE_SLUGS = ["about-us", "privacy"] as const;
/** Daftar yang sama ada di services/space-service/internal/models/faq.go dan career.go. */
const FAQ_CATEGORIES = ["Booking", "Payment", "Cancellation & Refund", "Space Owner", "Account & KYC", "Talent", "General"];
const EMPLOYMENT_TYPES = ["FULL_TIME", "PART_TIME", "CONTRACT", "INTERNSHIP"];

const options = (values: readonly string[]) => values.map((value) => ({ label: value, value }));
const locale: Field = { name: "locale", type: "select", required: true, defaultValue: "id", index: true, label: "Bahasa", options: options(LOCALES) };

export const Pages: CollectionConfig = {
  slug: "pages",
  labels: { singular: "Halaman", plural: "Halaman" },
  admin: { useAsTitle: "title", defaultColumns: ["title", "slug", "locale", "_status"] },
  versions: { drafts: true, maxPerDoc: 20 },
  indexes: [{ fields: ["slug", "locale"], unique: true }],
  fields: [
    { name: "slug", type: "select", required: true, label: "Halaman", options: options(PAGE_SLUGS) },
    locale,
    { name: "title", type: "text", required: true, label: "Judul" },
    { name: "content", type: "richText", required: true, label: "Isi" },
  ],
};

export const Faqs: CollectionConfig = {
  slug: "faqs",
  labels: { singular: "Pertanyaan", plural: "FAQ" },
  admin: { useAsTitle: "question", defaultColumns: ["question", "category", "locale", "sortOrder", "_status"] },
  versions: { drafts: true, maxPerDoc: 10 },
  fields: [
    locale,
    { name: "category", type: "select", required: true, defaultValue: "General", label: "Kategori", options: options(FAQ_CATEGORIES) },
    { name: "question", type: "text", required: true, label: "Pertanyaan" },
    { name: "answer", type: "richText", required: true, label: "Jawaban" },
    { name: "image", type: "upload", relationTo: "media", label: "Gambar" },
    { name: "imageUrl", type: "text", label: "Alamat gambar lama", admin: { position: "sidebar", description: "Dari data impor. Dipakai kalau Gambar kosong." } },
    { name: "sortOrder", type: "number", defaultValue: 0, label: "Urutan", admin: { position: "sidebar" } },
  ],
};

export const Careers: CollectionConfig = {
  slug: "careers",
  labels: { singular: "Lowongan", plural: "Karier" },
  admin: { useAsTitle: "title", defaultColumns: ["title", "department", "isActive", "expiresAt"] },
  fields: [
    { name: "title", type: "text", required: true, label: "Posisi", maxLength: 150 },
    { name: "department", type: "text", label: "Departemen" },
    { name: "location", type: "text", label: "Lokasi" },
    { name: "employmentType", type: "select", required: true, defaultValue: "FULL_TIME", label: "Jenis", options: options(EMPLOYMENT_TYPES) },
    { name: "description", type: "textarea", label: "Deskripsi" },
    { name: "requirements", type: "textarea", required: true, label: "Syarat", admin: { description: "Satu poin per baris." } },
    {
      name: "applyUrl",
      type: "text",
      label: "Alamat lamaran",
      validate: (value: string | null | undefined) => !value || /^(https?:\/\/|mailto:)/.test(value) || "Diawali https://, http://, atau mailto:",
    },
    { name: "expiresAt", type: "date", label: "Berlaku sampai" },
    { name: "isActive", type: "checkbox", defaultValue: true, label: "Tayang", admin: { position: "sidebar" } },
  ],
};
