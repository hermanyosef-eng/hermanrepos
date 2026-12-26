"use client";

import { APILoadingStatus, APIProvider, Map, Marker, useApiLoadingStatus, useMap } from "@vis.gl/react-google-maps";
import { useTheme } from "next-themes";
import { useEffect } from "react";
import { roundPoint } from "@/lib/geocode";
import type { MapProps } from "./types";

interface Props extends MapProps {
  apiKey: string;
  /** Skrip Google gagal dimuat atau key-nya ditolak. */
  onFail: () => void;
}

export default function GoogleMap({ apiKey, ...props }: Props) {
  return (
    <APIProvider apiKey={apiKey}>
      <Inner {...props} />
    </APIProvider>
  );
}

function Inner({ center, point, focus, labels, onPick, onFail }: Omit<Props, "apiKey">) {
  const status = useApiLoadingStatus();
  const map = useMap();
  const dark = useTheme().resolvedTheme === "dark";
  useEffect(() => {
    if (status === APILoadingStatus.FAILED || status === APILoadingStatus.AUTH_FAILURE) onFail();
  }, [status, onFail]);
  useEffect(() => {
    if (!map || !focus) return;
    map.setCenter(focus);
    map.setZoom(point ? 17 : 12);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [map, focus]);
  return (
    <Map
      defaultCenter={point ?? center}
      defaultZoom={point ? 17 : 12}
      colorScheme={dark ? "DARK" : "LIGHT"}
      gestureHandling="cooperative"
      streetViewControl={false}
      mapTypeControl={false}
      fullscreenControl={false}
      clickableIcons={false}
      onClick={(e) => e.detail.latLng && onPick(roundPoint(e.detail.latLng))}
    >
      {point && <Marker position={point} draggable title={labels.pin} onDragEnd={(e) => e.latLng && onPick(roundPoint(e.latLng.toJSON()))} />}
    </Map>
  );
}
