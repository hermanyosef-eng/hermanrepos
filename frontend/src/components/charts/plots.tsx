"use client";

import { useLocale } from "next-intl";
import type { ReactNode } from "react";
import { Area, AreaChart, Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { directionOf } from "@/i18n/config";
import type { AppLocale } from "@/i18n/config";
import { show, type ChartProps } from "./ChartCard";

const AXIS = { tick: { fill: "currentColor", fontSize: 12 }, tickLine: false, axisLine: false } as const;
const GRID = "color-mix(in srgb, currentColor 14%, transparent)";
const HEIGHT = 240;
const ROW = 40;

/** Grafik Recharts. Warnanya variabel CSS, jadi ikut berganti bersama tema dan area (owner atau admin). */
export default function Plot({ kind, rows, series, format, axis = format }: ChartProps) {
  const rtl = directionOf(useLocale() as AppLocale) === "rtl";
  const side = rtl ? "right" : "left";
  const sideways = kind === "bars";
  const lines = kind === "area" || kind === "line";
  // Huruf Arab bersambung digambar lebih lebar dari ukuran yang dihitung Recharts.
  const GAP = rtl && rows.some((r) => r.label.length > 2) ? 24 : 4;
  const margin = { top: 8, right: rtl ? 0 : 12, bottom: 0, left: rtl ? 12 : 0 };
  const tooltip = (
    <Tooltip
      cursor={lines ? { stroke: "currentColor", strokeOpacity: 0.35 } : { fill: "currentColor", fillOpacity: 0.06 }}
      content={({ active, payload }) => {
        const row = payload?.[0]?.payload as ChartProps["rows"][number] | undefined;
        return active && row ? <Hint row={row} series={series} format={format} rtl={rtl} /> : null;
      }}
    />
  );
  const data = [...rows];
  let chart: ReactNode;
  if (lines) {
    chart = (
      <AreaChart data={data} margin={margin} accessibilityLayer>
        <CartesianGrid vertical={false} stroke={GRID} />
        <XAxis dataKey="label" reversed={rtl} padding={{ left: 16, right: 16 }} interval="equidistantPreserveStart" minTickGap={GAP} {...AXIS} />
        <YAxis orientation={side} width={64} tickFormatter={axis} tickCount={4} {...AXIS} />
        {tooltip}
        {series.map((s) => (
          <Area key={s.key} dataKey={(r) => r.values[s.key]} name={s.label} type="linear" stroke={s.color} strokeWidth={2} fill={s.color} fillOpacity={kind === "area" ? 0.12 : 0} dot={kind === "line" ? lonely(rows, s.key, s.color) : false} activeDot={{ r: 5 }} isAnimationActive={false} />
        ))}
      </AreaChart>
    );
  } else {
    chart = (
      <BarChart data={data} layout={sideways ? "vertical" : "horizontal"} margin={margin} barCategoryGap={sideways ? 10 : "20%"} accessibilityLayer>
        <CartesianGrid vertical={sideways} horizontal={!sideways} stroke={GRID} />
        {sideways ? (
          <>
            <XAxis type="number" reversed={rtl} tickFormatter={axis} tickCount={5} allowDecimals={false} {...AXIS} />
            <YAxis type="category" dataKey="label" orientation={side} width={112} interval={0} {...AXIS} tickFormatter={short} />
          </>
        ) : (
          <>
            <XAxis dataKey="label" reversed={rtl} interval="equidistantPreserveStart" minTickGap={GAP} {...AXIS} />
            <YAxis orientation={side} width={series.length > 1 || kind === "counts" ? 36 : 64} tickFormatter={axis} tickCount={4} allowDecimals={false} {...AXIS} />
          </>
        )}
        {tooltip}
        {series.map((s, i) => (
          <Bar
            key={s.key}
            dataKey={(r) => r.values[s.key]}
            name={s.label}
            stackId="a"
            fill={s.color}
            maxBarSize={24}
            // Hanya ujung datanya yang membulat; garis kosong tipis memisahkan bagian yang bertumpuk.
            radius={i < series.length - 1 ? 0 : sideways ? [0, 4, 4, 0] : [4, 4, 0, 0]}
            stroke={series.length > 1 ? "var(--chart-gap)" : undefined}
            strokeWidth={series.length > 1 ? 2 : 0}
            isAnimationActive={false}
          />
        ))}
      </BarChart>
    );
  }
  const height = sideways ? Math.max(rows.length, 2) * ROW + 40 : HEIGHT;
  // Recharts menghitung posisi dari kiri, jadi wadahnya selalu ltr dan sumbunya yang dibalik.
  return (
    <div dir="ltr" className="text-zinc-600 dark:text-zinc-300">
      <ResponsiveContainer width="100%" height={height} initialDimension={{ width: 480, height }}>
        {chart}
      </ResponsiveContainer>
    </div>
  );
}

/** Titik yang tetangganya kosong tidak membentuk garis, jadi digambar sebagai bulatan. */
const lonely = (rows: ChartProps["rows"], key: string, color: string) =>
  function Dot({ cx, cy, index = 0 }: { cx?: number; cy?: number; index?: number }) {
    const at = (i: number) => rows[i]?.values[key] ?? null;
    return at(index) !== null && at(index - 1) === null && at(index + 1) === null ? <circle key={index} cx={cx} cy={cy} r={3} fill={color} /> : <g key={index} />;
  };

const short = (label: string) => (label.length > 16 ? `${label.slice(0, 15)}…` : label);

function Hint({ row, series, format, rtl }: Pick<ChartProps, "series" | "format"> & { row: ChartProps["rows"][number]; rtl: boolean }) {
  return (
    <div dir={rtl ? "rtl" : "ltr"} className="glass-panel rounded-2xl bg-white/90 px-4 py-3 text-sm text-ink dark:bg-zinc-900/90 dark:text-paper">
      <p className="font-semibold">{row.title ?? row.label}</p>
      {series.map((s) => (
        <p key={s.key} className="flex items-center gap-2">
          <span className="size-2.5 shrink-0 rounded-full" style={{ background: s.color }} aria-hidden />
          {s.label}
          <span className="ms-auto ps-3 font-semibold tabular-nums">{show(row.values[s.key], format)}</span>
        </p>
      ))}
      {row.note && <p className="text-zinc-600 dark:text-zinc-300">{row.note}</p>}
    </div>
  );
}
