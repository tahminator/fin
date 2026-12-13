import type { FeatureCollection, Point } from "geojson";
import type { GeoJSONSource, Map as MapLibreMap, SymbolLayerSpecification } from "maplibre-gl";

import {
  clusterPinImage,
  pinHeadCenter,
  pinHeight,
  pinImage,
  shadowPad,
} from "@/lib/map-style/images";
import { fonts } from "@/lib/map-style/label-layers";
import type { Place } from "@/lib/places";

export const placeSourceId = "places";

export const clusterLayerId = "place-clusters";

export const placeLayerId = "place-points";

export const selectedLayerId = "place-selected";

const tipToHead = pinHeight - shadowPad - pinHeadCenter;

const countSize = 13;

function pinLayout(image: string, size: number): NonNullable<SymbolLayerSpecification["layout"]> {
  return {
    "icon-image": image,
    "icon-size": size,
    "icon-anchor": "bottom",
    "icon-offset": [0, shadowPad],
    "icon-allow-overlap": true,
    "symbol-z-order": "viewport-y",
  };
}

function placeFeatures(places: readonly Place[]): FeatureCollection<Point> {
  return {
    type: "FeatureCollection",
    features: places.map((place) => ({
      type: "Feature",
      geometry: {
        type: "Point",
        coordinates: [place.longitude, place.latitude],
      },
      properties: { key: place.key, count: place.transactions.length },
    })),
  };
}

export function addPlaceLayers(map: MapLibreMap, places: readonly Place[]) {
  map.addSource(placeSourceId, {
    type: "geojson",
    data: placeFeatures(places),
    cluster: true,
    clusterRadius: 44,
    clusterMaxZoom: 16,
  });
  map.addLayer({
    id: clusterLayerId,
    type: "symbol",
    source: placeSourceId,
    filter: ["has", "point_count"],
    layout: {
      ...pinLayout(clusterPinImage, 1.1),
      "text-field": ["get", "point_count_abbreviated"],
      "text-font": fonts.semibold,
      "text-size": countSize,
      "text-offset": [0, -(tipToHead * 1.1) / countSize],
      "text-allow-overlap": true,
    },
    paint: { "text-color": "#ffffff" },
  });
  map.addLayer({
    id: placeLayerId,
    type: "symbol",
    source: placeSourceId,
    filter: ["!", ["has", "point_count"]],
    layout: pinLayout(pinImage, 0.9),
  });
  map.addLayer({
    id: selectedLayerId,
    type: "symbol",
    source: placeSourceId,
    filter: ["==", ["get", "key"], ""],
    layout: pinLayout(pinImage, 1.35),
  });
}

export function highlightPlace(map: MapLibreMap, key: string | null) {
  if (map.getLayer(selectedLayerId) === undefined) {
    return;
  }

  map.setFilter(selectedLayerId, [
    "all",
    ["!", ["has", "point_count"]],
    ["==", ["get", "key"], key ?? ""],
  ]);
  map.setFilter(placeLayerId, [
    "all",
    ["!", ["has", "point_count"]],
    ["!=", ["get", "key"], key ?? ""],
  ]);
}

export async function clusterKeys(map: MapLibreMap, clusterId: number): Promise<string[]> {
  const source = map.getSource<GeoJSONSource>(placeSourceId);

  if (source === undefined) {
    return [];
  }

  const leaves = await source.getClusterLeaves(clusterId, Number.POSITIVE_INFINITY, 0);

  return leaves.flatMap((leaf) => {
    const key: unknown = leaf.properties?.["key"];

    return typeof key === "string" ? [key] : [];
  });
}

export function setPlaceData(map: MapLibreMap, places: readonly Place[]) {
  void map.getSource<GeoJSONSource>(placeSourceId)?.setData(placeFeatures(places));
}

export function removePlaceLayers(map: MapLibreMap) {
  for (const layer of [selectedLayerId, placeLayerId, clusterLayerId]) {
    if (map.getLayer(layer) !== undefined) {
      map.removeLayer(layer);
    }
  }

  if (map.getSource(placeSourceId) !== undefined) {
    map.removeSource(placeSourceId);
  }
}
