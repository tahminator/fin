import type { StyleSpecification } from "maplibre-gl";

import { baseLayers, boundaryLayers, buildingLayers } from "@/lib/map-style/base-layers";
import { labelLayers } from "@/lib/map-style/label-layers";
import { darkPalette, lightPalette } from "@/lib/map-style/palette";
import { roadLayers } from "@/lib/map-style/road-layers";

export function mapStyle(dark: boolean): StyleSpecification {
  const palette = dark ? darkPalette : lightPalette;

  return {
    version: 8,
    name: dark ? "fin-dark" : "fin-light",
    glyphs: `${globalThis.location.origin}/map-fonts/{fontstack}/{range}.pbf`,
    light: {
      anchor: "viewport",
      color: "#ffffff",
      intensity: dark ? 0.2 : 0.3,
      position: [1.3, 210, 35],
    },
    sources: {
      openmaptiles: {
        type: "vector",
        url: "https://tiles.openfreemap.org/planet",
      },
    },
    layers: [
      ...baseLayers(palette),
      ...boundaryLayers(palette),
      ...roadLayers(palette),
      ...buildingLayers(palette),
      ...labelLayers(palette),
    ],
  };
}
