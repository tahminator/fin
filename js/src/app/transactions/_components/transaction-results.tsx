import { Link } from "react-router";

import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { Button } from "@/components/ui/button";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useTransactions } from "@/lib/queries/transactions";
import { isSearching } from "@/lib/transaction-search";
import type { TransactionSearch } from "@/lib/transaction-search";

export function TransactionResults({
  accountId,
  excludeAccountId,
  search,
}: {
  accountId: string | undefined;
  excludeAccountId: string[];
  search: TransactionSearch;
}) {
  const transactions = useTransactions(accountId, excludeAccountId, search);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  if (transactions.isPending) {
    return <TransactionListSkeleton />;
  }

  if (transactions.isError) {
    return <ErrorState error={transactions.error} onRetry={transactions.refetch} />;
  }

  if (transactions.data.length === 0) {
    if (isSearching(search)) {
      return (
        <EmptyState
          title="No matching transactions"
          description="Try fewer words, a wider date range or a different amount."
        />
      );
    }

    return excludeAccountId.length > 0 ? (
      <EmptyState
        title="No transactions in the shown accounts"
        description="Some accounts are hidden by the filter."
        action={
          <Button variant="outline" asChild>
            <Link to="/transactions">Show all accounts</Link>
          </Button>
        }
      />
    ) : (
      <EmptyState title="No transactions yet" />
    );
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
