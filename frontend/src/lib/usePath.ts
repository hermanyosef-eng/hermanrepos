import { usePathname } from "next/navigation";
import { toWeb } from "./mobile";

/** usePathname tanpa awalan /m. Pakai ini untuk membandingkan alamat: di server nilainya tanpa /m, di browser ponsel dengan /m. */
export const usePath = () => toWeb(usePathname());
