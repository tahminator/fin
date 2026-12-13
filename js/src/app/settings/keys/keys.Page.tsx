import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { FormCardSkeleton, LoadingRegion } from "@/components/skeletons";
import { useProviderKeys } from "@/lib/queries/provider-keys";

function ProviderKeyCards() {
  const keys = useProviderKeys();

  if (keys.isPending) {
    return (
      <LoadingRegion label="Loading provider keys">
        <FormCardSkeleton fields={3} />
        <FormCardSkeleton />
      </LoadingRegion>
    );
  }

  if (keys.isError) {
    return <ErrorState error={keys.error} onRetry={keys.refetch} />;
  }

  return (
    <>
      <PlaidKeysCard keys={keys.data} />
      <AlpacaKeysCard alpaca={keys.data.alpaca} />
    </>
  );
}

export function KeysPage() {
  return (
    <DetailPanel title="Provider Keys" backLabel="Settings" backTo="/settings">
      <ProviderKeyCards />
    </DetailPanel>
  );
}
