import type { FormEvent } from "react";

/** Pengganti form action: isian tidak dikosongkan kalau gagal. send mengembalikan true untuk mengosongkannya. */
export const submitKeeping = (send: (form: FormData) => Promise<boolean>) => (event: FormEvent<HTMLFormElement>) => {
  event.preventDefault();
  const element = event.currentTarget;
  void send(new FormData(element)).then((clear) => clear && element.reset());
};
