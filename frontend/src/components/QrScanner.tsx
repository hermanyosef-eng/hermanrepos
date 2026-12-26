"use client";

import { Camera, CameraOff } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";

const VIEW = "qr-view";
type State = "off" | "starting" | "on" | "denied" | "missing";

/** Kamera pembaca QR. Kamera mati sendiri setelah satu kode terbaca, dan saat halamannya ditinggalkan. */
export function QrScanner({ onScan }: { onScan: (text: string) => void }) {
  const t = useTranslations("checkin");
  const [state, setState] = useState<State>("off");
  const stop = useRef<(() => void) | null>(null);
  const alive = useRef(true);
  const latest = useRef(onScan);
  useEffect(() => {
    latest.current = onScan;
  });
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
      stop.current?.();
    };
  }, []);

  async function start() {
    setState("starting");
    try {
      const { Html5Qrcode, Html5QrcodeSupportedFormats } = await import("html5-qrcode");
      if (!alive.current) return;
      const reader = new Html5Qrcode(VIEW, { formatsToSupport: [Html5QrcodeSupportedFormats.QR_CODE], verbose: false });
      let done = false;
      const finish = () => {
        if (done) return;
        done = true;
        stop.current = null;
        reader
          .stop()
          .then(() => reader.clear())
          .catch(() => undefined); // Videonya sudah hilang bersama halamannya.
        if (alive.current) setState("off");
      };
      await reader.start(
        { facingMode: "environment" },
        { fps: 10 }, // Tanpa kotak bidik: QR terbaca di bagian mana pun dari gambar.
        (text) => {
          if (done) return; // Satu kode bisa terbaca di beberapa frame berurutan.
          finish();
          latest.current(text);
        },
        undefined,
      );
      if (done) return;
      stop.current = finish;
      if (alive.current) setState("on");
      else finish();
    } catch (err) {
      if (alive.current) setState(/NotAllowed|Permission/i.test(String(err)) ? "denied" : "missing");
    }
  }

  return (
    <div className="grid grid-cols-1 gap-4">
      <div className={`relative w-full max-w-md overflow-hidden rounded-[24px] bg-zinc-900/[0.05] dark:bg-white/10 ${state === "on" ? "" : "aspect-square"}`}>
        {/* Tinggi video ikut kameranya. Library memotong gambar menurut ukuran elemen ini, jadi jangan di-crop dengan object-fit. */}
        <div id={VIEW} className="w-full" />
        {state !== "on" && (
          <div role="status" className="absolute inset-0 grid content-center justify-items-center gap-3 p-6 text-center">
            {state === "denied" || state === "missing" ? (
              <CameraOff className="size-10" strokeWidth={1.5} aria-hidden />
            ) : (
              <Camera className="size-10" strokeWidth={1.5} aria-hidden />
            )}
            <p className="max-w-xs">{t(`camera-${state}`)}</p>
          </div>
        )}
      </div>
      {state === "on" ? (
        <button type="button" className="btn-quiet min-h-11 justify-self-start px-6" onClick={() => stop.current?.()}>
          {t("stopCamera")}
        </button>
      ) : (
        <button type="button" className="btn min-h-11 justify-self-start" disabled={state === "starting"} onClick={() => void start()}>
          {t("startCamera")}
        </button>
      )}
    </div>
  );
}
