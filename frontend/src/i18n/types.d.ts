import type en from "../../messages/en.json";
import type { AppLocale } from "./config";

// Kunci teks yang salah ketik langsung ditolak TypeScript.
declare module "next-intl" {
  interface AppConfig {
    Locale: AppLocale;
    Messages: typeof en;
  }
}
