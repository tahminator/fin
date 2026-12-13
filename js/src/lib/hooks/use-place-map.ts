import { useCallback, useRef, useState } from "react";

import type { MapRef } from "@/components/ui/map";
import type { Place } from "@/lib/places";

export function usePlaceMap(places: readonly Place[]) {
  const [selectedKeys, setSelectedKeys] = useState<string[] | null>(null);
  const mapRef = useRef<MapRef | null>(null);

  const select = useCallback((keys: string[] | null) => {
    setSelectedKeys(keys);
  }, []);

  const focusPlace = (key: string) => {
    const place = places.find((candidate) => candidate.key === key);
    const map = mapRef.current;

    select([key]);

    if (place !== undefined && map !== null) {
      map.flyTo({
        center: [place.longitude, place.latitude],
        zoom: Math.max(map.getZoom(), 17),
        speed: 1.4,
        curve: 1.3,
      });
    }
  };

  const selected = places.filter((place) => selectedKeys?.includes(place.key) === true);

  return {
    mapRef,
    select,
    selected,
    selectedKey: selected.length === 1 ? (selected[0]?.key ?? null) : null,
    focusPlace,
  };
}
