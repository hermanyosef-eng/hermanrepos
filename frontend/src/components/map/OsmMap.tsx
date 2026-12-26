"use client";

import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { useEffect, useRef } from "react";
import { roundPoint } from "@/lib/geocode";
import type { MapProps } from "./types";

const PIN = `<svg viewBox="0 0 32 42" width="32" height="42" aria-hidden="true"><path d="M16 1C7.7 1 1 7.7 1 16c0 10.6 12.6 22.8 14 24.2a1.4 1.4 0 0 0 2 0C18.4 38.8 31 26.6 31 16 31 7.7 24.3 1 16 1Z" fill="var(--brand)" stroke="#fff" stroke-width="2"/><circle cx="16" cy="16" r="5.5" fill="#fff"/></svg>`;

/** Peta OpenStreetMap, dipakai tanpa key Google Maps. */
export default function OsmMap({ center, point, focus, labels, onPick }: MapProps) {
  const box = useRef<HTMLDivElement>(null);
  const map = useRef<L.Map | null>(null);
  const marker = useRef<L.Marker | null>(null);
  const pick = useRef(onPick);
  useEffect(() => {
    pick.current = onPick;
  });
  const start = useRef({ center, point, labels });

  useEffect(() => {
    const first = start.current;
    const m = L.map(box.current!, { zoomControl: false, scrollWheelZoom: false }).setView(first.point ?? first.center, first.point ? 17 : 12);
    map.current = m;
    L.control.zoom({ zoomInTitle: first.labels.zoomIn, zoomOutTitle: first.labels.zoomOut }).addTo(m);
    m.attributionControl.setPrefix(false);
    L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener noreferrer">OpenStreetMap</a> contributors',
    }).addTo(m);
    // Roda mouse baru memperbesar peta setelah petanya diklik, supaya halaman tetap bisa digulir melewatinya.
    m.on("focus", () => m.scrollWheelZoom.enable());
    m.on("blur", () => m.scrollWheelZoom.disable());
    m.on("click", (e) => pick.current(roundPoint(e.latlng.wrap())));
    const resize = new ResizeObserver(() => m.invalidateSize());
    resize.observe(box.current!);
    return () => {
      resize.disconnect();
      m.remove();
      map.current = marker.current = null;
    };
  }, []);

  useEffect(() => {
    if (!map.current) return;
    if (!point) {
      marker.current?.remove();
      marker.current = null;
    } else if (marker.current) {
      marker.current.setLatLng(point);
    } else {
      const pin = L.marker(point, {
        draggable: true,
        autoPan: true,
        title: labels.pin,
        alt: labels.pin,
        icon: L.divIcon({ html: PIN, className: "", iconSize: [32, 42], iconAnchor: [16, 41] }),
      }).addTo(map.current);
      pin.on("dragend", () => pick.current(roundPoint(pin.getLatLng().wrap())));
      marker.current = pin;
    }
  }, [point, labels.pin]);

  useEffect(() => {
    if (focus) map.current?.setView(focus, point ? 17 : 12);
    // Hanya saat diminta; memindahkan pin sendiri tidak menggeser peta.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [focus]);

  return <div ref={box} dir="ltr" className="size-full" />;
}
