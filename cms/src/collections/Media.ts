import type { CollectionConfig } from "payload";

export const Media: CollectionConfig = {
  slug: "media",
  labels: { singular: "Gambar", plural: "Gambar" },
  // Poster dan sampul tampil di website tanpa login.
  access: { read: () => true },
  upload: {
    staticDir: process.env.PAYLOAD_MEDIA_DIR || "media",
    mimeTypes: ["image/jpeg", "image/png", "image/webp"],
    imageSizes: [{ name: "large", width: 1200, withoutEnlargement: true }],
  },
  fields: [{ name: "alt", type: "text" }],
};
