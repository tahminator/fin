import type { FillLayerSpecification, LayerSpecification } from "maplibre-gl";

import type { MapPalette } from "@/lib/map-style/palette";

const source = "openmaptiles";

function landuseColor(palette: MapPalette): NonNullable<FillLayerSpecification["paint"]> {
  return {
    "fill-color": [
      "match",
      ["get", "class"],
      ["hospital"],
      palette.hospital,
      ["school", "university", "college", "kindergarten"],
      palette.school,
      ["retail", "commercial"],
      palette.retail,
      ["industrial", "railway"],
      palette.industrial,
      ["cemetery", "pitch", "playground", "garden"],
      palette.park,
      palette.urban,
    ],
    "fill-opacity": ["interpolate", ["linear"], ["zoom"], 10, 0, 12, 1],
  };
}

export function baseLayers(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "land",
      type: "background",
      paint: { "background-color": palette.land },
    },
    {
      id: "landcover",
      type: "fill",
      source,
      "source-layer": "landcover",
      filter: ["in", ["get", "class"], ["literal", ["grass", "wood", "sand", "ice", "wetland"]]],
      paint: {
        "fill-color": [
          "match",
          ["get", "class"],
          "wood",
          palette.wood,
          "sand",
          palette.sand,
          "ice",
          palette.ice,
          palette.park,
        ],
        "fill-opacity": ["match", ["get", "class"], "grass", 0.6, 1],
        "fill-antialias": false,
      },
    },
    {
      id: "landuse",
      type: "fill",
      source,
      "source-layer": "landuse",
      minzoom: 10,
      filter: ["!=", ["get", "class"], "residential"],
      paint: landuseColor(palette),
    },
    {
      id: "park",
      type: "fill",
      source,
      "source-layer": "park",
      paint: { "fill-color": palette.park, "fill-antialias": false },
    },
    {
      id: "airport",
      type: "fill",
      source,
      "source-layer": "aeroway",
      minzoom: 11,
      filter: ["==", ["geometry-type"], "Polygon"],
      paint: { "fill-color": palette.airport },
    },
    {
      id: "water",
      type: "fill",
      source,
      "source-layer": "water",
      filter: ["!=", ["get", "brunnel"], "tunnel"],
      paint: { "fill-color": palette.water },
    },
    {
      id: "waterway",
      type: "line",
      source,
      "source-layer": "waterway",
      filter: ["!=", ["get", "brunnel"], "tunnel"],
      paint: {
        "line-color": palette.water,
        "line-width": ["interpolate", ["exponential", 1.4], ["zoom"], 8, 0.5, 18, 8],
      },
    },
  ];
}

export function buildingLayers(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "building",
      type: "fill",
      source,
      "source-layer": "building",
      minzoom: 14,
      maxzoom: 16,
      paint: {
        "fill-color": palette.building,
        "fill-outline-color": palette.buildingOutline,
        "fill-opacity": ["interpolate", ["linear"], ["zoom"], 14, 0, 15, 1],
      },
    },
    {
      id: "building-3d",
      type: "fill-extrusion",
      source,
      "source-layer": "building",
      minzoom: 15,
      filter: ["!=", ["get", "hide_3d"], true],
      paint: {
        "fill-extrusion-color": palette.buildingTop,
        "fill-extrusion-height": [
          "interpolate",
          ["linear"],
          ["zoom"],
          15,
          0,
          16,
          ["coalesce", ["get", "render_height"], 6],
        ],
        "fill-extrusion-base": ["coalesce", ["get", "render_min_height"], 0],
        "fill-extrusion-opacity": 0.9,
        "fill-extrusion-vertical-gradient": true,
      },
    },
  ];
}

export function boundaryLayers(palette: MapPalette): LayerSpecification[] {
  return [
    {
      id: "boundary",
      type: "line",
      source,
      "source-layer": "boundary",
      filter: [
        "all",
        ["<=", ["get", "admin_level"], 4],
        ["!=", ["get", "maritime"], 1],
        ["!=", ["get", "disputed"], 1],
      ],
      paint: {
        "line-color": palette.boundary,
        "line-width": ["interpolate", ["linear"], ["zoom"], 3, 0.6, 10, 1.4],
        "line-dasharray": [3, 2],
      },
    },
  ];
}
