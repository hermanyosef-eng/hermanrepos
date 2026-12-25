import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import type en from "../../messages/en.json";

/** generateMetadata untuk halaman yang judulnya tetap. */
export const titled =
  (key: Exclude<keyof typeof en.meta, "book">, extra: Metadata = {}) =>
  async (): Promise<Metadata> => ({ ...extra, title: (await getTranslations("meta"))(key) });

export const PRIVATE: Metadata = { robots: { index: false, follow: false } };
