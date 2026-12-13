import { LngLatBounds } from "maplibre-gl";
import type { Map as MapLibreMap, MapMouseEvent } from "maplibre-gl";
import { useEffect } from "react";

import { useMap } from "@/components/ui/map";
import { bindMapImages } from "@/lib/map-style/images";
import {
  addPlaceLayers,
  clusterKeys,
  clusterLayerId,
  highlightPlace,
  placeLayerId,
  removePlaceLayers,
  setPlaceData,
} from "@/lib/place-map-layers";
import type { Place } from "@/lib/places";

const wheelZoomRate = 1 / 150;

const trackpadZoomRate = 1 / 45;

export const placeFitPadding = { top: 48, right: 40, bottom: 40, left: 40 };

function placeBounds(places: readonly Place[]): LngLatBounds {
  const bounds = new LngLatBounds();

  for (const place of places) {
    bounds.extend([place.longitude, place.latitude]);
  }

  return bounds;
}

function clickHandler(map: MapLibreMap, select: (keys: string[] | null) => void) {
  return (event: MapMouseEvent) => {
    const feature = map
      .queryRenderedFeatures(event.point, { layers: [clusterLayerId, placeLayerId] })
      .at(0);
    const clusterId: unknown = feature?.properties["cluster_id"];
    const key: unknown = feature?.properties["key"];

    if (typeof clusterId === "number") {
      void clusterKeys(map, clusterId).then(select);
    } else if (typeof key === "string") {
      select([key]);
    } else {
      select(null);
    }
  };
}

function pointerHandlers(map: MapLibreMap) {
  return {
    enter: () => {
      map.getCanvas().style.cursor = "pointer";
    },
    leave: () => {
      map.getCanvas().style.cursor = "";
    },
  };
}

export function usePlaceLayers(
  places: readonly Place[],
  selectedKey: string | null,
  select: (keys: string[] | null) => void,
) {
  const { map, isLoaded } = useMap();
  useEffect(() => {
    if (map === null || !isLoaded) {
      return () => {};
    }

    const onClick = clickHandler(map, select);
    const pointer = pointerHandlers(map);

    bindMapImages(map);
    map
      .getContainer()
      .querySelector(".maplibregl-ctrl-attrib")
      ?.classList.remove("maplibregl-compact-show");
    addPlaceLayers(map, []);
    map.on("click", onClick);
    map.on("mouseenter", [clusterLayerId, placeLayerId], pointer.enter);
    map.on("mouseleave", [clusterLayerId, placeLayerId], pointer.leave);

    return () => {
      map.off("click", onClick);
      map.off("mouseenter", [clusterLayerId, placeLayerId], pointer.enter);
      map.off("mouseleave", [clusterLayerId, placeLayerId], pointer.leave);
      removePlaceLayers(map);
    };
  }, [map, isLoaded, select]);

  useEffect(() => {
    if (map === null || !isLoaded || places.length === 0) {
      return;
    }

    setPlaceData(map, places);
    map.fitBounds(placeBounds(places), { padding: placeFitPadding, maxZoom: 15, duration: 500 });
    select(null);
  }, [map, isLoaded, places, select]);

  useEffect(() => {
    map?.scrollZoom.setWheelZoomRate(wheelZoomRate);
    map?.scrollZoom.setZoomRate(trackpadZoomRate);
  }, [map]);

  useEffect(() => {
    if (map !== null && isLoaded) {
      highlightPlace(map, selectedKey);
    }
  }, [map, isLoaded, selectedKey]);
}
