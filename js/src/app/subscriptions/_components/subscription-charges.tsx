import { ErrorState } from "@/components/error-state";
import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useSubscriptionTransactions } from "@/lib/queries/transactions";

export function SubscriptionCharges({ subscriptionId }: { subscriptionId: string }) {
  const transactions = useSubscriptionTransactions(subscriptionId);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  if (transactions.isPending) {
    return <TransactionListSkeleton />;
  }

  if (transactions.isError) {
    return <ErrorState error={transactions.error} onRetry={transactions.refetch} />;
  }

  return (
    <TransactionList
      transactions={transactions.data}
      accountsById={accountsById}
      basePath={`/subscriptions/${subscriptionId}`}
      hasMore={transactions.hasNextPage}
      loadingMore={transactions.isFetchingNextPage}
      onLoadMore={transactions.fetchNextPage}
    />
  );
}
