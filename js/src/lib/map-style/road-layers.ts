import type { ExpressionSpecification, LayerSpecification } from "maplibre-gl";

import { matchClass } from "@/lib/map-style/match-class";
import type { MapPalette } from "@/lib/map-style/palette";

const source = "openmaptiles";

const roadClasses = [
  "motorway",
  "trunk",
  "primary",
  "secondary",
  "tertiary",
  "minor",
  "service",
] as const;

type RoadClass = (typeof roadClasses)[number];

type WidthStops = Record<RoadClass, readonly [number, number, number, number]>;

const zoomStops = [8, 12, 15, 19] as const;

const fillWidths: WidthStops = {
  motorway: [1, 2.6, 7, 24],
  trunk: [0.8, 2.2, 6, 22],
  primary: [0.6, 2, 6, 22],
  secondary: [0.3, 1.4, 4.5, 18],
  tertiary: [0, 1.2, 4, 16],
  minor: [0, 0.6, 2.6, 12],
  service: [0, 0, 1.4, 7],
};

const casingWidths: WidthStops = {
  motorway: [1.4, 3.6, 9, 28],
  trunk: [1.2, 3.2, 8, 26],
  primary: [1, 3, 8, 26],
  secondary: [0.6, 2.2, 6, 21],
  tertiary: [0, 2, 5.5, 19],
  minor: [0, 1.2, 3.8, 15],
  service: [0, 0, 2.4, 9],
};

const roadFilter: ExpressionSpecification = ["in", ["get", "class"], ["literal", [...roadClasses]]];

function widthAt(widths: WidthStops, stop: number): ExpressionSpecification {
  return matchClass(
    roadClasses.map((roadClass) => [roadClass, widths[roadClass][stop] ?? 0] as const),
    0,
  );
}

function lineWidth(widths: WidthStops): ExpressionSpecification {
  const stops = zoomStops.flatMap((zoom, index) => [zoom, widthAt(widths, index)]);

  return ["interpolate", ["exponential", 1.5], ["zoom"], ...stops] as ExpressionSpecification;
}

function roadColor(palette: MapPalette, casing: boolean): ExpressionSpecification {
  return [
    "match",
    ["get", "class"],
    "motorway",
    casing ? palette.motorwayCasing : palette.motorway,
    ["trunk", "primary", "secondary"],
    casing ? palette.roadMajorCasing : palette.roadMajor,
    casing ? palette.roadMinorCasing : palette.roadMinor,
  ];
}

const sortKey: ExpressionSpecification = [
  "match",
  ["get", "class"],
  "motorway",
  7,
  "trunk",
  6,
  "primary",
  5,
  "secondary",
  4,
  "tertiary",
  3,
  "minor",
  2,
  1,
];

function roadPair(palette: MapPalette, bridge: boolean): LayerSpecification[] {
  const suffix = bridge ? "bridge" : "road";
  const filter: ExpressionSpecification = [
    "all",
    roadFilter,
    bridge ? ["==", ["get", "brunnel"], "bridge"] : ["!=", ["get", "brunnel"], "bridge"],
  ];
  const tunnelOpacity: ExpressionSpecification = ["match", ["get", "brunnel"], "tunnel", 0.5, 1];

  return [
    {
      id: `${suffix}-casing`,
      type: "line",
      source,
      "source-layer": "transportation",
      filter,
      layout: {
        "line-cap": "round",
        "line-join": "round",
        "line-sort-key": sortKey,
      },
      paint: {
        "line-color": roadColor(palette, true),
        "line-width": lineWidth(casingWidths),
        "line-opacity": tunnelOpacity,
      },
    },
    {
      id: `${suffix}-fill`,
      type: "line",
      source,
      "source-layer": "transportation",
      filter,
      layout: {
        "line-cap": "round",
        "line-join": "round",
        "line-sort-key": sortKey,
      },
      paint: {
        "line-color": roadColor(palette, false),
        "line-width": lineWidth(fillWidths),
        "line-opacity": tunnelOpacity,
      },
    },
  ];
}

export function roadLayers(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "path",
      type: "line",
      source,
      "source-layer": "transportation",
      minzoom: 15,
      filter: ["in", ["get", "class"], ["literal", ["path", "track"]]],
      layout: { "line-cap": "round" },
      paint: {
        "line-color": palette.path,
        "line-width": ["interpolate", ["linear"], ["zoom"], 15, 0.8, 19, 2.5],
        "line-dasharray": [1.5, 1.5],
      },
    },
    {
      id: "rail",
      type: "line",
      source,
      "source-layer": "transportation",
      minzoom: 12,
      filter: ["in", ["get", "class"], ["literal", ["rail", "transit"]]],
      paint: {
        "line-color": palette.rail,
        "line-width": ["interpolate", ["linear"], ["zoom"], 12, 0.8, 18, 2.5],
      },
    },
    ...roadPair(palette, false),
    ...roadPair(palette, true),
  ];
}
