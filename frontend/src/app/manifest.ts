import type { MetadataRoute } from "next";

/** Warna kanvas dan brand dari DESIGN.md. Warna status bar per tema diatur viewport.themeColor di layout. */
export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "LockinSpace",
    short_name: "LockinSpace",
    id: "/",
    start_url: "/",
    scope: "/",
    display: "standalone",
    background_color: "#F6F6F9",
    theme_color: "#6D28D9",
    icons: [
      { src: "/icons/icon-192.png", sizes: "192x192", type: "image/png" },
      { src: "/icons/icon-512.png", sizes: "512x512", type: "image/png" },
      { src: "/icons/maskable-512.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ],
  };
}
