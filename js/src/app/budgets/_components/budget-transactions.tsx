import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useBudgetTransactions } from "@/lib/queries/budgets";
import type { Budget } from "@/lib/types/api";

export function BudgetTransactions({ budget }: { budget: Budget }) {
  const transactions = useBudgetTransactions(budget.id);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  if (transactions.isPending) {
    return <TransactionListSkeleton />;
  }

  if (transactions.isError) {
    return <ErrorState error={transactions.error} onRetry={transactions.refetch} />;
  }

  if (transactions.data.length === 0) {
    return (
      <EmptyState
        title={budget.period === "weekly" ? "Nothing spent this week" : "Nothing spent this month"}
        description="Purchases that count toward this budget will show up here."
      />
    );
  }

  return (
    <TransactionList
      transactions={transactions.data}
      accountsById={accountsById}
      basePath={`/budgets/${budget.id}`}
      hasMore={transactions.hasNextPage}
      loadingMore={transactions.isFetchingNextPage}
      onLoadMore={transactions.fetchNextPage}
    />
  );
}
