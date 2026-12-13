import { ChevronRightIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { placeSummary } from "@/lib/places";
import type { Place } from "@/lib/places";

export function PlaceList({
  places,
  onSelect,
}: {
  places: readonly Place[];
  onSelect: (key: string) => void;
}) {
  const sorted = places.toSorted(
    (left, right) =>
      right.transactions.length - left.transactions.length || left.name.localeCompare(right.name),
  );

  return (
    <ListSection header={`${places.length} places`} label="Places">
      {sorted.map((place) => (
        <ListRow key={place.key} className="p-0 not-first:before:left-4">
          <button
            type="button"
            className="flex min-h-13 w-full items-center gap-3 px-4 py-2 text-left active:bg-fill"
            onClick={() => {
              onSelect(place.key);
            }}
          >
            <ListRowLabel title={place.name} subtitle={placeSummary(place)} />
            <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" />
          </button>
        </ListRow>
      ))}
    </ListSection>
  );
}
