import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useTransactions } from "@/lib/queries/transactions";

export function TransactionResults({
  accountId,
  excludeAccountId,
}: {
  accountId: string | undefined;
  excludeAccountId: string[];
}) {
  const transactions = useTransactions(accountId, excludeAccountId);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  if (transactions.isPending) {
    return <TransactionListSkeleton />;
  }

  if (transactions.isError) {
    return <ErrorState error={transactions.error} onRetry={transactions.refetch} />;
  }

  if (transactions.data.length === 0) {
    return <EmptyState title="No transactions yet" />;
  }

  return (
    <TransactionList
      transactions={transactions.data}
      accountsById={accountsById}
      basePath="/transactions"
      hasMore={transactions.hasNextPage}
      loadingMore={transactions.isFetchingNextPage}
      onLoadMore={transactions.fetchNextPage}
    />
  );
}
