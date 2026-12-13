import type { Map as MapLibreMap } from "maplibre-gl";

import { poiDotImage } from "@/lib/map-style/label-layers";

export const pinImage = "fin-pin";

export const clusterPinImage = "fin-pin-cluster";

const pixelRatio = 3;

const headRadius = 14;

const tailHeight = 7;

export const shadowPad = 4;

export const pinWidth = (headRadius + shadowPad) * 2;

export const pinHeight = headRadius * 2 + tailHeight + shadowPad * 2;

export const pinHeadCenter = shadowPad + headRadius;

const sdfRadius = 8;

function poiDot(): ImageData {
  const size = 32;
  const center = size / 2;
  const radius = 9;
  const data = new Uint8ClampedArray(size * size * 4);

  for (let row = 0; row < size; row++) {
    for (let column = 0; column < size; column++) {
      const distance = Math.hypot(column + 0.5 - center, row + 0.5 - center) - radius;
      const alpha = Math.max(0, Math.min(255, 191 - (255 * distance) / sdfRadius));

      data[(row * size + column) * 4 + 3] = alpha;
    }
  }

  return new ImageData(data, size, size);
}

function balloonPath(context: CanvasRenderingContext2D) {
  const centerX = pinWidth / 2;
  const centerY = pinHeadCenter;
  const tipY = centerY + headRadius + tailHeight;
  const spread = 0.42;

  context.beginPath();
  context.arc(centerX, centerY, headRadius, Math.PI / 2 + spread, Math.PI / 2 - spread);
  context.lineTo(centerX, tipY);
  context.closePath();
}

function drawBalloon(context: CanvasRenderingContext2D, color: string, ring: string) {
  context.shadowColor = "rgba(0, 0, 0, 0.28)";
  context.shadowBlur = 3;
  context.shadowOffsetY = 1;
  balloonPath(context);
  context.fillStyle = ring;
  context.fill();
  context.shadowColor = "transparent";
  context.lineWidth = 1.5;
  context.strokeStyle = ring;
  context.stroke();
  context.fillStyle = color;
  context.fill();
}

function drawGlyph(context: CanvasRenderingContext2D) {
  context.beginPath();
  context.arc(pinWidth / 2, pinHeadCenter, 4.5, 0, Math.PI * 2);
  context.fillStyle = "#ffffff";
  context.fill();
}

function pin(color: string, ring: string, glyph: boolean): ImageData {
  const canvas = globalThis.document.createElement("canvas");

  canvas.width = pinWidth * pixelRatio;
  canvas.height = pinHeight * pixelRatio;

  const context = canvas.getContext("2d", { willReadFrequently: true });

  if (context === null) {
    return new ImageData(1, 1);
  }

  context.scale(pixelRatio, pixelRatio);
  drawBalloon(context, color, ring);

  if (glyph) {
    drawGlyph(context);
  }

  return context.getImageData(0, 0, canvas.width, canvas.height);
}

function cssColor(name: string, fallback: string): string {
  const value = getComputedStyle(globalThis.document.documentElement).getPropertyValue(name).trim();

  return value === "" ? fallback : value;
}

function addMissing(map: MapLibreMap, id: string, image: () => ImageData) {
  if (!map.hasImage(id)) {
    const sdf = id === poiDotImage;

    map.addImage(id, image(), { sdf, pixelRatio: sdf ? 2 : pixelRatio });
  }
}

export function bindMapImages(map: MapLibreMap) {
  const color = cssColor("--primary", "#0088ff");
  const ring = "#ffffff";

  addMissing(map, pinImage, () => pin(color, ring, true));
  addMissing(map, clusterPinImage, () => pin(color, ring, false));
  addMissing(map, poiDotImage, poiDot);
}
