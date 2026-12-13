import { lazy, Suspense, useMemo } from "react";

import { MapCard, MapNote, MapSkeleton, mapHeight } from "@/app/transactions/_components/map-card";
import { ErrorState } from "@/components/error-state";
import { RangePicker } from "@/components/range-picker";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";
import { groupIntoPlaces } from "@/lib/places";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useTransactionLocations } from "@/lib/queries/transactions";
import { summaryRangePhrase, summaryRanges } from "@/lib/summary-range";

const PlaceMap = lazy(async () => {
  const { PlaceMap: Component } = await import("@/app/transactions/_components/place-map");

  return { default: Component };
});

export function TransactionMapView({
  accountId,
  excludeAccountId,
}: {
  accountId: string | undefined;
  excludeAccountId: string[];
}) {
  const { range, setRange } = useSummaryRange();
  const locations = useTransactionLocations(accountId, excludeAccountId, range);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));
  const items = locations.data?.items;
  const places = useMemo(() => groupIntoPlaces(items ?? []), [items]);

  const picker = <RangePicker options={summaryRanges} range={range} onSelect={setRange} />;

  if (locations.isPending) {
    return (
      <MapCard footer={picker}>
        <MapSkeleton />
      </MapCard>
    );
  }

  if (locations.isError) {
    return (
      <MapCard footer={picker}>
        <ErrorState error={locations.error} onRetry={locations.refetch} />
      </MapCard>
    );
  }

  if (places.length === 0) {
    return (
      <MapCard footer={picker}>
        <div className={`flex ${mapHeight} flex-col items-center justify-center gap-1 px-6`}>
          <p className="type-headline">No places {summaryRangePhrase(range)}</p>
          <MapNote>
            Only transactions your connections share a location for appear on the map.
          </MapNote>
        </div>
      </MapCard>
    );
  }

  const note = locations.data.truncated ? (
    <MapNote>
      Showing the {locations.data.items.length.toLocaleString()} most recent. Tap a place or group
      to see transactions.
    </MapNote>
  ) : (
    <MapNote>Tap a place or group to see what’s there.</MapNote>
  );

  return (
    <Suspense
      fallback={
        <MapCard footer={picker}>
          <MapSkeleton />
        </MapCard>
      }
    >
      <PlaceMap places={places} accountsById={accountsById} footer={picker} note={note} />
    </Suspense>
  );
}
