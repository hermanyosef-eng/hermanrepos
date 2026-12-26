import type { Point } from "@/lib/maps";

export interface MapProps {
  /** Tengah peta saat belum ada pin. */
  center: Point;
  point: Point | null;
  /** Objek baru membuat peta pindah ke titik itu. */
  focus: Point | null;
  labels: { pin: string; zoomIn: string; zoomOut: string };
  onPick: (point: Point) => void;
}
