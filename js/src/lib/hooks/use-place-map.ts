import { LngLatBounds, Map as MapLibreMap, setWorkerUrl } from "maplibre-gl";
import type { MapMouseEvent } from "maplibre-gl";
import workerUrl from "maplibre-gl/dist/maplibre-gl-worker.mjs?url";
import { useCallback, useRef, useState } from "react";

import {
  addPlaceLayers,
  clusterKeys,
  clusterLayerId,
  highlightPlace,
  mapStyle,
  placeLayerId,
} from "@/lib/place-map-layers";
import type { Place } from "@/lib/places";

setWorkerUrl(workerUrl);

function placeBounds(places: readonly Place[]): LngLatBounds {
  const bounds = new LngLatBounds();

  for (const place of places) {
    bounds.extend([place.longitude, place.latitude]);
  }

  return bounds;
}

function featureAt(map: MapLibreMap, event: MapMouseEvent) {
  return map.queryRenderedFeatures(event.point, { layers: [clusterLayerId, placeLayerId] }).at(0);
}

function bindPointer(map: MapLibreMap) {
  for (const layer of [clusterLayerId, placeLayerId]) {
    map.on("mouseenter", layer, () => {
      map.getCanvas().style.cursor = "pointer";
    });
    map.on("mouseleave", layer, () => {
      map.getCanvas().style.cursor = "";
    });
  }
}

function bindClicks(map: MapLibreMap, select: (keys: string[] | null) => void) {
  map.on("click", (event) => {
    const feature = featureAt(map, event);
    const clusterId: unknown = feature?.properties["cluster_id"];
    const key: unknown = feature?.properties["key"];

    if (typeof clusterId === "number") {
      void clusterKeys(map, clusterId).then(select);
    } else if (typeof key === "string") {
      select([key]);
    } else {
      select(null);
    }
  });
}

export function usePlaceMap(places: readonly Place[], dark: boolean) {
  const [selectedKeys, setSelectedKeys] = useState<string[] | null>(null);
  const mapRef = useRef<MapLibreMap | null>(null);

  const select = useCallback((keys: string[] | null) => {
    setSelectedKeys(keys);

    if (mapRef.current !== null) {
      highlightPlace(mapRef.current, keys?.length === 1 ? (keys[0] ?? null) : null);
    }
  }, []);

  const containerRef = useCallback(
    (container: HTMLDivElement | null) => {
      if (container === null) {
        return () => {};
      }

      const map = new MapLibreMap({
        container,
        style: mapStyle(dark),
        bounds: placeBounds(places),
        fitBoundsOptions: { padding: { top: 40, right: 40, bottom: 56, left: 40 }, maxZoom: 15 },
        attributionControl: { compact: true },
        dragRotate: false,
        pitchWithRotate: false,
      });

      map.touchZoomRotate.disableRotation();
      map.on("load", () => {
        addPlaceLayers(map, places);
        container
          .querySelector(".maplibregl-ctrl-attrib")
          ?.classList.remove("maplibregl-compact-show");
      });
      bindPointer(map);
      bindClicks(map, select);
      mapRef.current = map;
      setSelectedKeys(null);

      return () => {
        mapRef.current = null;
        map.remove();
      };
    },
    [places, dark, select],
  );

  const focusPlace = (key: string) => {
    const place = places.find((candidate) => candidate.key === key);

    select([key]);

    if (place !== undefined && mapRef.current !== null) {
      mapRef.current.easeTo({
        center: [place.longitude, place.latitude],
        zoom: Math.max(mapRef.current.getZoom(), 17),
      });
    }
  };

  return {
    containerRef,
    selected: places.filter((place) => selectedKeys?.includes(place.key) === true),
    focusPlace,
  };
}
