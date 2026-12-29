"use client";

import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api, onPinRequired, toApiError, type ApiError } from "@/lib/api";
import { CodeField, type Challenge } from "./CodeFields";
import { FormError } from "./FormError";
import { Modal } from "./Modal";

/** "enter": PIN sudah ada. "intro": belum ada, atau lupa. Challenge terisi: kodenya sedang menunggu diisi. */
type Step = { name: "enter" } | { name: "intro" } | { name: "create"; challenge: Challenge };

/**
 * Dialog PIN transaksi, dipasang sekali di layout. Setiap request yang dijawab PIN_REQUIRED berhenti di sini, lalu diulang
 * otomatis setelah PIN benar, jadi tombol bayar, tarik saldo, dan rekening tidak perlu mengurusnya sendiri.
 */
export function PinDialog() {
  const [step, setStep] = useState<Step | null>(null);
  const resolve = useRef<(token: string | null) => void>(null);

  const done = useCallback((token: string | null) => {
    resolve.current?.(token);
    resolve.current = null;
    setStep(null);
  }, []);

  useEffect(
    () =>
      onPinRequired(async () => {
        const { set } = await api<{ set: boolean }>("/pin");
        resolve.current?.(null);
        return new Promise<string | null>((r) => {
          resolve.current = r;
          setStep(set ? { name: "enter" } : { name: "intro" });
        });
      }),
    [],
  );

  return step ? <PinForm step={step} setStep={setStep} done={done} /> : null;
}

function PinForm({ step, setStep, done }: { step: Step; setStep: (s: Step) => void; done: (token: string | null) => void }) {
  const t = useTranslations("pin");
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const { pin, code } = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError(null);
    try {
      if (step.name === "intro") {
        setStep({ name: "create", challenge: await api<Challenge>("/pin/code", { method: "POST" }) });
      } else {
        if (step.name === "create") await api("/pin", { method: "PUT", body: { challenge_id: step.challenge.challenge_id, code, pin } });
        done((await api<{ pin_token: string }>("/pin/verify", { method: "POST", body: { pin } })).pin_token);
      }
    } catch (err) {
      setError(toApiError(err));
    }
    setBusy(false);
  }

  return (
    <Modal title={t(step.name === "enter" ? "title" : "createTitle")} onClose={() => done(null)}>
      <form onSubmit={submit} className="grid gap-4">
        <p>{t(step.name === "enter" ? "note" : "createNote")}</p>
        <FormError error={error} />
        {step.name === "create" && <CodeField />}
        {step.name !== "intro" && (
          <label className="field">
            {t(step.name === "enter" ? "pin" : "newPin")}
            <input
              name="pin"
              type="password"
              required
              inputMode="numeric"
              pattern="[0-9]{6}"
              maxLength={6}
              autoComplete={step.name === "enter" ? "off" : "new-password"}
              className="glass-input tracking-[0.5em]"
            />
          </label>
        )}
        <button className="btn" disabled={busy}>
          {t(step.name === "intro" ? "sendCode" : step.name === "create" ? "save" : "confirm")}
        </button>
        {step.name === "enter" && (
          <button type="button" className="justify-self-start underline underline-offset-4" onClick={() => setStep({ name: "intro" })}>
            {t("forgot")}
          </button>
        )}
      </form>
    </Modal>
  );
}
