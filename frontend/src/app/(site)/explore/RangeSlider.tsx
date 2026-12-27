import type { MouseEvent } from "react";

interface Thumb {
  label: string;
  value: number;
  /** Nilai yang dibacakan pembaca layar. */
  text: string;
  onChange: (value: number) => void;
}

/** Slider dengan satu atau dua thumb. Warna brand mengisi dari awal sampai thumb, atau di antara dua thumb. */
export function RangeSlider({ max, step = 1, thumbs }: { max: number; step?: number; thumbs: Thumb[] }) {
  // Browser menaruh thumb di kelipatan step, jadi garis warnanya mengikuti posisi yang sama.
  const share = (n: number) => Math.min(Math.round(n / step) * step, max) / max;
  const from = thumbs.length > 1 ? share(thumbs[0]!.value) : 0;
  const to = share(thumbs.at(-1)!.value);
  const edge = (part: number) => `calc(10px + ${part} * (100% - 20px))`; // Pusat thumb 20px tidak pernah sampai ke tepi.
  /** Klik di garis memindahkan thumb yang paling dekat. */
  const jump = (e: MouseEvent<HTMLDivElement>) => {
    if (e.target instanceof HTMLInputElement) return; // Sudah ditangani thumb-nya.
    const box = e.currentTarget.getBoundingClientRect();
    const part = Math.min(Math.max((e.clientX - box.left - 10) / (box.width - 20), 0), 1);
    const at = getComputedStyle(e.currentTarget).direction === "rtl" ? 1 - part : part;
    const right = thumbs.at(-1)!;
    const nearest = Math.abs(at - from) < Math.abs(at - to) && thumbs.length > 1 ? thumbs[0]! : right;
    nearest.onChange(Math.round((at * max) / step) * step);
  };
  return (
    <div className="relative h-11 w-full min-w-0 cursor-pointer" onClick={jump}>
      <span aria-hidden className="absolute inset-x-0 top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-zinc-900/15 dark:bg-white/20" />
      <span
        aria-hidden
        className="absolute top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-brand"
        style={{ insetInlineStart: thumbs.length > 1 ? edge(from) : 0, insetInlineEnd: edge(1 - to) }}
      />
      {thumbs.map((t, i) => (
        <input
          key={t.label}
          type="range"
          min={0}
          max={max}
          step={step}
          value={Math.min(t.value, max)}
          aria-label={t.label}
          aria-valuetext={t.text}
          onChange={(e) => t.onChange(Number(e.target.value))}
          // Kedua thumb bisa bertumpuk di ujung kanan. Yang kiri naik ke atas, supaya masih bisa ditarik kembali.
          className={`range-thumb absolute inset-0 size-full ${i === 0 && thumbs.length > 1 && from > 0.5 ? "z-10" : ""}`}
        />
      ))}
    </div>
  );
}
