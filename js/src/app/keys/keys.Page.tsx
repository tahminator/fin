import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import { ErrorState } from "@/components/error-state";
import { LoadingState } from "@/components/loading-state";
import { PageHeader } from "@/components/page-header";
import { useProviderKeys } from "@/lib/queries/provider-keys";

function ProviderKeyCards() {
  const keys = useProviderKeys();

  if (keys.isPending) {
    return <LoadingState />;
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
    <>
      <PageHeader title="Provider keys" />
      <ProviderKeyCards />
    </>
  );
}
