import { CurrencyList } from "@/app/subscriptions/_components/currency-list";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { ListSkeleton, LoadingRegion } from "@/components/skeletons";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useSubscriptions } from "@/lib/queries/subscriptions";

export function SubscriptionList({ hide }: { hide: string[] }) {
  const subscriptions = useSubscriptions(hide);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  if (subscriptions.isPending) {
    return (
      <LoadingRegion label="Loading subscriptions">
        <Card>
          <CardContent>
            <Skeleton className="h-8 w-32" />
          </CardContent>
        </Card>
        <ListSkeleton rows={4} leading="badge" />
      </LoadingRegion>
    );
  }

  if (subscriptions.isError) {
    return <ErrorState error={subscriptions.error} onRetry={subscriptions.refetch} />;
  }

  const { currencies } = subscriptions.data;

  if (currencies.length === 0) {
    return <EmptyState title="No subscriptions" />;
  }

  return currencies.map((currency) => (
    <CurrencyList
      key={currency.currency}
      subscriptions={currency}
      accountsById={accountsById}
      hide={hide}
      showCurrency={currencies.length > 1}
    />
  ));
}
