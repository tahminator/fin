import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useCategoryTransactions } from "@/lib/queries/transactions";

export function CategoryTransactions({ category, hide }: { category: string; hide: string[] }) {
  const transactions = useCategoryTransactions(category, hide);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  if (transactions.isPending) {
    return <TransactionListSkeleton />;
  }

  if (transactions.isError) {
    return <ErrorState error={transactions.error} onRetry={transactions.refetch} />;
  }

  if (transactions.data.length === 0) {
    return <EmptyState title="No transactions in this category" />;
  }

  return (
    <TransactionList
      transactions={transactions.data}
      accountsById={accountsById}
      basePath={`/spending/${category}`}
      hasMore={transactions.hasNextPage}
      loadingMore={transactions.isFetchingNextPage}
      onLoadMore={transactions.fetchNextPage}
    />
  );
}
