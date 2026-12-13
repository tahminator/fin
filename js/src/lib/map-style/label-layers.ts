import type { ExpressionSpecification, LayerSpecification } from "maplibre-gl";

import { matchClass } from "@/lib/map-style/match-class";
import type { MapPalette } from "@/lib/map-style/palette";

const source = "openmaptiles";

export const poiDotImage = "fin-poi-dot";

export const fonts = {
  regular: ["Inter-Regular"],
  medium: ["Inter-Medium"],
  semibold: ["Inter-SemiBold"],
};

const name: ExpressionSpecification = [
  "coalesce",
  ["get", "name:en"],
  ["get", "name:latin"],
  ["get", "name"],
];

type PoiGroup = keyof MapPalette["poi"];

const poiGroups: Partial<Record<PoiGroup, readonly string[]>> = {
  food: ["restaurant", "fast_food", "cafe", "bar", "beer", "ice_cream", "bakery", "food_court"],
  shop: [
    "shop",
    "grocery",
    "clothing_store",
    "jewelry",
    "furniture",
    "hardware",
    "mobile_phone",
    "electronics",
    "books",
    "gift",
    "shoes",
    "florist",
    "alcohol_shop",
    "department_store",
    "convenience",
  ],
  park: ["park", "garden", "playground", "campsite", "zoo", "golf"],
  health: ["hospital", "pharmacy", "doctors", "dentist", "veterinary"],
  education: ["school", "college", "university", "library", "kindergarten"],
  transit: ["railway", "ferry_terminal", "aerialway", "airport"],
  lodging: ["lodging"],
  fun: ["cinema", "theatre", "music", "art_gallery", "museum", "attraction", "stadium"],
};

const poiGroupNames: readonly PoiGroup[] = [
  "food",
  "shop",
  "park",
  "health",
  "education",
  "transit",
  "lodging",
  "fun",
];

const hiddenPoiClasses = ["bus", "entrance", "parking", "bicycle_parking", "toilets", "atm"];

function poiColor(palette: MapPalette): ExpressionSpecification {
  return matchClass(
    poiGroupNames.map((group) => [[...(poiGroups[group] ?? [])], palette.poi[group]] as const),
    palette.poi.other,
  );
}

interface PoiTier {
  id: string;
  minzoom: number;
  ranks: readonly [number, number];
}

function poiLayer(palette: MapPalette, { id, minzoom, ranks }: PoiTier): LayerSpecification {
  return {
    id,
    type: "symbol",
    source,
    "source-layer": "poi",
    minzoom,
    filter: [
      "all",
      ["has", "name"],
      ["!", ["in", ["get", "class"], ["literal", hiddenPoiClasses]]],
      [">=", ["coalesce", ["get", "rank"], 99], ranks[0]],
      ["<=", ["coalesce", ["get", "rank"], 99], ranks[1]],
    ],
    layout: {
      "symbol-sort-key": ["coalesce", ["get", "rank"], 99],
      "icon-image": poiDotImage,
      "icon-size": 0.5,
      "text-field": name,
      "text-font": fonts.medium,
      "text-size": 11.5,
      "text-max-width": 8,
      "text-variable-anchor": ["left", "right", "top"],
      "text-radial-offset": 0.85,
      "text-justify": "auto",
      "text-optional": true,
    },
    paint: {
      "icon-color": poiColor(palette),
      "icon-halo-color": palette.labelHalo,
      "icon-halo-width": 1.5,
      "text-color": poiColor(palette),
      "text-halo-color": palette.labelHalo,
      "text-halo-width": 1.4,
    },
  };
}

function localPlaceLayers(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "place-neighbourhood",
      type: "symbol",
      source,
      "source-layer": "place",
      minzoom: 12,
      maxzoom: 17,
      filter: ["in", ["get", "class"], ["literal", ["suburb", "neighbourhood", "quarter"]]],
      layout: {
        "text-field": name,
        "text-font": fonts.medium,
        "text-size": 11,
        "text-transform": "uppercase",
        "text-letter-spacing": 0.08,
        "text-max-width": 7,
      },
      paint: {
        "text-color": palette.labelSoft,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1.2,
      },
    },
    {
      id: "place-town",
      type: "symbol",
      source,
      "source-layer": "place",
      minzoom: 8,
      maxzoom: 15,
      filter: ["in", ["get", "class"], ["literal", ["town", "village"]]],
      layout: {
        "text-field": name,
        "text-font": fonts.medium,
        "text-size": ["interpolate", ["linear"], ["zoom"], 8, 11, 14, 14],
        "text-max-width": 8,
      },
      paint: {
        "text-color": palette.label,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1.4,
      },
    },
  ];
}

function regionPlaceLayers(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "place-city",
      type: "symbol",
      source,
      "source-layer": "place",
      maxzoom: 14,
      filter: ["==", ["get", "class"], "city"],
      layout: {
        "symbol-sort-key": ["coalesce", ["get", "rank"], 99],
        "text-field": name,
        "text-font": fonts.semibold,
        "text-size": ["interpolate", ["linear"], ["zoom"], 4, 12, 12, 18],
        "text-max-width": 8,
      },
      paint: {
        "text-color": palette.label,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1.6,
      },
    },
    {
      id: "place-region",
      type: "symbol",
      source,
      "source-layer": "place",
      maxzoom: 8,
      filter: ["in", ["get", "class"], ["literal", ["state", "country"]]],
      layout: {
        "text-field": name,
        "text-font": fonts.medium,
        "text-size": ["match", ["get", "class"], "country", 13, 11],
        "text-transform": "uppercase",
        "text-letter-spacing": 0.12,
        "text-max-width": 8,
      },
      paint: {
        "text-color": palette.labelSoft,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1.2,
      },
    },
  ];
}

function lineLabels(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "water-name",
      type: "symbol",
      source,
      "source-layer": "water_name",
      filter: [
        "any",
        ["!=", ["geometry-type"], "Point"],
        ["in", ["get", "class"], ["literal", ["ocean", "sea", "bay", "strait"]]],
      ],
      layout: {
        "text-field": name,
        "text-font": fonts.regular,
        "text-size": 12,
        "text-letter-spacing": 0.05,
        "text-max-width": 6,
      },
      paint: {
        "text-color": palette.waterLabel,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1,
      },
    },
    {
      id: "road-name",
      type: "symbol",
      source,
      "source-layer": "transportation_name",
      minzoom: 13,
      filter: ["!", ["in", ["get", "class"], ["literal", ["path", "track", "rail", "transit"]]]],
      layout: {
        "symbol-placement": "line",
        "text-field": name,
        "text-font": fonts.medium,
        "text-size": ["interpolate", ["linear"], ["zoom"], 13, 9.5, 18, 12],
        "text-letter-spacing": 0.02,
        "symbol-spacing": 350,
        "text-padding": 6,
        "text-rotation-alignment": "map",
        "text-pitch-alignment": "viewport",
      },
      paint: {
        "text-color": palette.roadLabel,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1.5,
      },
    },
  ];
}

export function labelLayers(palette: MapPalette): LayerSpecification[] {
  return [
    ...lineLabels(palette),
    {
      id: "park-name",
      type: "symbol",
      source,
      "source-layer": "park",
      minzoom: 13,
      filter: ["has", "name"],
      layout: {
        "text-field": name,
        "text-font": fonts.medium,
        "text-size": 11.5,
        "text-max-width": 7,
      },
      paint: {
        "text-color": palette.poi.park,
        "text-halo-color": palette.labelHalo,
        "text-halo-width": 1.4,
      },
    },
    poiLayer(palette, { id: "poi-major", minzoom: 15, ranks: [0, 4] }),
    poiLayer(palette, { id: "poi-minor", minzoom: 17, ranks: [5, 20] }),
    ...localPlaceLayers(palette),
    ...regionPlaceLayers(palette),
  ];
}
