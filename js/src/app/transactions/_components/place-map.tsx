import "@/app/transactions/_components/place-map.css";
import type { ReactNode } from "react";

import { MapCard, mapHeight } from "@/app/transactions/_components/map-card";
import { PlaceList } from "@/app/transactions/_components/place-list";
import { PlaceMapCanvas } from "@/app/transactions/_components/place-map-canvas";
import { TransactionList } from "@/components/transaction-list";
import { usePlaceMap } from "@/lib/hooks/use-place-map";
import { placeSummary } from "@/lib/places";
import type { Place } from "@/lib/places";
import type { Account } from "@/lib/types/api";

function SelectedPlace({
  place,
  accountsById,
}: {
  place: Place;
  accountsById: ReadonlyMap<string, Account>;
}) {
  return (
    <section aria-label={place.name} className="flex flex-col gap-3">
      <div className="min-w-0 px-1">
        <h2 className="truncate type-title3 font-semibold">{place.name}</h2>
        <p className="truncate type-subheadline text-muted-foreground">{placeSummary(place)}</p>
      </div>
      <TransactionList
        transactions={place.transactions}
        accountsById={accountsById}
        basePath="/transactions"
        hasMore={false}
        loadingMore={false}
        onLoadMore={async () => {}}
      />
    </section>
  );
}

interface PlaceMapProps {
  places: readonly Place[];
  accountsById: ReadonlyMap<string, Account>;
  footer: ReactNode;
  note: ReactNode;
}

export function PlaceMap({ places, accountsById, footer, note }: PlaceMapProps) {
  const { mapRef, select, selected, selectedKey, focusPlace } = usePlaceMap(places);
  const [only] = selected;

  return (
    <div className="flex flex-col gap-6">
      <MapCard
        footer={
          <>
            {footer}
            {selected.length === 0 ? note : null}
          </>
        }
      >
        <div role="application" aria-label="Map of transactions" className={`${mapHeight} w-full`}>
          <PlaceMapCanvas
            mapRef={mapRef}
            places={places}
            selectedKey={selectedKey}
            onSelect={select}
          />
        </div>
      </MapCard>
      {selected.length > 1 ? <PlaceList places={selected} onSelect={focusPlace} /> : null}
      {selected.length === 1 && only !== undefined ? (
        <SelectedPlace place={only} accountsById={accountsById} />
      ) : null}
    </div>
  );
}
