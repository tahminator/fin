import { Link } from "react-router";

import { DeleteAccountCard } from "@/app/_components/delete-account/delete-account-card";
import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { FormCardSkeleton, LoadingRegion } from "@/components/skeletons";
import { useProviderKeys } from "@/lib/queries/provider-keys";

function ProviderKeyCards() {
  const keys = useProviderKeys();

  if (keys.isPending) {
    return (
      <LoadingRegion label="Loading settings">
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

export function SettingsPage() {
  return (
    <>
      <PageHeader title="Settings" />
      <ProviderKeyCards />
      <DeleteAccountCard />
      <p className="px-1 text-center type-footnote text-muted-foreground">
        <Link to="/terms" className="font-medium text-primary underline-offset-3 hover:underline">
          Terms you accepted
        </Link>
      </p>
    </>
  );
}
