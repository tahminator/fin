import type { FeatureCollection, Point } from "geojson";
import type { GeoJSONSource, Map as MapLibreMap } from "maplibre-gl";

import type { Place } from "@/lib/places";

export const placeSourceId = "places";

export const clusterLayerId = "place-clusters";

export const placeLayerId = "place-points";

export const selectedLayerId = "place-selected";

const lightStyle = "https://tiles.openfreemap.org/styles/positron";

const darkStyle = "https://tiles.openfreemap.org/styles/dark";

export function mapStyle(dark: boolean): string {
  return dark ? darkStyle : lightStyle;
}

function cssColor(name: string, fallback: string): string {
  const value = getComputedStyle(globalThis.document.documentElement).getPropertyValue(name).trim();

  return value === "" ? fallback : value;
}

function placeFeatures(places: readonly Place[]): FeatureCollection<Point> {
  return {
    type: "FeatureCollection",
    features: places.map((place) => ({
      type: "Feature",
      geometry: { type: "Point", coordinates: [place.longitude, place.latitude] },
      properties: { key: place.key, count: place.transactions.length },
    })),
  };
}

export function addPlaceLayers(map: MapLibreMap, places: readonly Place[]) {
  const primary = cssColor("--primary", "#0088ff");
  const ring = cssColor("--background", "#ffffff");

  map.addSource(placeSourceId, {
    type: "geojson",
    data: placeFeatures(places),
    cluster: true,
    clusterRadius: 36,
    clusterMaxZoom: 16,
  });
  map.addLayer({
    id: clusterLayerId,
    type: "circle",
    source: placeSourceId,
    filter: ["has", "point_count"],
    paint: {
      "circle-color": primary,
      "circle-radius": ["step", ["get", "point_count"], 15, 5, 19, 15, 24],
      "circle-stroke-color": ring,
      "circle-stroke-width": 2,
    },
  });
  map.addLayer({
    id: "place-cluster-count",
    type: "symbol",
    source: placeSourceId,
    filter: ["has", "point_count"],
    layout: {
      "text-field": ["get", "point_count_abbreviated"],
      "text-font": ["Noto Sans Bold"],
      "text-size": 13,
      "text-allow-overlap": true,
    },
    paint: { "text-color": "#ffffff" },
  });
  map.addLayer({
    id: placeLayerId,
    type: "circle",
    source: placeSourceId,
    filter: ["!", ["has", "point_count"]],
    paint: {
      "circle-color": primary,
      "circle-opacity": 0.85,
      "circle-radius": ["min", 13, ["+", 7, ["*", 1.5, ["sqrt", ["get", "count"]]]]],
      "circle-stroke-color": ring,
      "circle-stroke-width": 2,
    },
  });
  map.addLayer({
    id: selectedLayerId,
    type: "circle",
    source: placeSourceId,
    filter: ["==", ["get", "key"], ""],
    paint: {
      "circle-color": "rgba(0,0,0,0)",
      "circle-radius": ["min", 18, ["+", 12, ["*", 1.5, ["sqrt", ["get", "count"]]]]],
      "circle-stroke-color": primary,
      "circle-stroke-width": 3,
    },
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
