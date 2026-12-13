import { LngLatBounds } from "maplibre-gl";
import type { Ref } from "react";

import { Map, MapControls } from "@/components/ui/map";
import type { MapRef } from "@/components/ui/map";
import { useIsDark } from "@/lib/hooks/use-is-dark";
import { placeFitPadding, usePlaceLayers } from "@/lib/hooks/use-place-layers";
import { mapStyle } from "@/lib/map-style/style";
import type { Place } from "@/lib/places";

const mapStyles = { light: mapStyle(false), dark: mapStyle(true) };

function initialBounds(places: readonly Place[]): LngLatBounds {
  const bounds = new LngLatBounds();

  for (const place of places) {
    bounds.extend([place.longitude, place.latitude]);
  }

  return bounds;
}

interface PlaceLayersProps {
  places: readonly Place[];
  selectedKey: string | null;
  onSelect: (keys: string[] | null) => void;
}

function PlaceLayers({ places, selectedKey, onSelect }: PlaceLayersProps) {
  usePlaceLayers(places, selectedKey, onSelect);

  return null;
}

interface PlaceMapCanvasProps extends PlaceLayersProps {
  mapRef: Ref<MapRef>;
}

export function PlaceMapCanvas({ mapRef, places, selectedKey, onSelect }: PlaceMapCanvasProps) {
  const dark = useIsDark();

  return (
    <Map
      ref={mapRef}
      className="fin-place-map"
      theme={dark ? "dark" : "light"}
      styles={mapStyles}
      bounds={initialBounds(places)}
      fitBoundsOptions={{ padding: placeFitPadding, maxZoom: 15 }}
      maxPitch={60}
      fadeDuration={200}
    >
      <MapControls position="top-right" showZoom={false} showCompass />
      <PlaceLayers places={places} selectedKey={selectedKey} onSelect={onSelect} />
    </Map>
  );
}
