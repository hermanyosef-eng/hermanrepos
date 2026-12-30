import { useSyncExternalStore } from "react";
import { isPhone } from "./mobile";

const noChange = () => () => {};

/** false saat dirender server, supaya hasilnya sama dengan render pertama di browser. */
export const usePhone = () =>
  useSyncExternalStore(
    noChange,
    () => isPhone(navigator.userAgent),
    () => false,
  );
