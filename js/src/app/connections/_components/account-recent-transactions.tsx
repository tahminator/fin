import { ChevronRightIcon } from "lucide-react";
import { Link } from "react-router";

import { accountTransactionPath } from "@/app/connections/_components/account-links";
import { ErrorState } from "@/components/error-state";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDate, formatMoney, isNegative } from "@/lib/format";
import { useTransactions } from "@/lib/queries/transactions";
import type { Transaction } from "@/lib/types/api";
import { cn } from "@/lib/utils";

const recentCount = 5;

function RecentTransactionRow({ transaction }: { transaction: Transaction }) {
  const date = formatDate(transaction.postedOn);

  return (
    <ListRow className="p-0 not-first:before:left-4">
      <Link
        to={accountTransactionPath(transaction.accountId, transaction.id)}
        state={{ title: transaction.merchantName ?? transaction.name }}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
      >
        <ListRowLabel
          title={transaction.merchantName ?? transaction.name}
          subtitle={transaction.pending ? `Pending · ${date}` : date}
        />
        <p
          className={cn(
            "shrink-0 type-body tabular-nums",
            isNegative(transaction.amount) ? null : "text-success",
          )}
        >
          {formatMoney(transaction.amount, transaction.currency)}
        </p>
      </Link>
    </ListRow>
  );
}

function RecentTransactionRows({ accountId }: { accountId: string }) {
  const transactions = useTransactions(accountId);

  if (transactions.isPending) {
    return (
      <ListRow>
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <Skeleton className="h-4 w-36" />
          <Skeleton className="h-3 w-20" />
        </div>
        <Skeleton className="h-4 w-16" />
      </ListRow>
    );
  }

  if (transactions.isError) {
    return (
      <ListRow>
        <ErrorState error={transactions.error} onRetry={transactions.refetch} />
      </ListRow>
    );
  }

  if (transactions.data.length === 0) {
    return (
      <ListRow className="type-subheadline text-muted-foreground">No transactions yet</ListRow>
    );
  }

  return (
    <>
      {transactions.data.slice(0, recentCount).map((transaction) => (
        <RecentTransactionRow key={transaction.id} transaction={transaction} />
      ))}
      <ListRow className="p-0 not-first:before:left-4">
        <Link
          to={{ pathname: "/transactions", search: new URLSearchParams({ accountId }).toString() }}
          className="flex min-h-13 w-full items-center justify-between gap-3 px-4 py-2 active:bg-fill"
        >
          <span className="type-body text-primary">See all</span>
          <ChevronRightIcon className="size-4 text-muted-foreground" aria-hidden="true" />
        </Link>
      </ListRow>
    </>
  );
}

export function AccountRecentTransactions({ accountId }: { accountId: string }) {
  return (
    <ListSection header="Recent transactions">
      <RecentTransactionRows accountId={accountId} />
    </ListSection>
  );
}
