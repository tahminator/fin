import { useState } from "react";

import { AccountList } from "@/app/_components/home/account-list";
import { ActivityCard } from "@/app/_components/home/activity-card";
import { BalanceSummary } from "@/app/_components/home/balance-summary";
import { SubscriptionsRow } from "@/app/_components/home/subscriptions-row";
import { ErrorState } from "@/components/error-state";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useCashSummary } from "@/lib/queries/summary";
import type { Account } from "@/lib/types/api";

interface AccountsOverviewProps {
  accounts: Account[];
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function AccountsOverview({
  accounts,
  hasMore,
  loadingMore,
  onLoadMore,
}: AccountsOverviewProps) {
  const [hiddenAccountIds, setHiddenAccountIds] = useState<string[]>([]);
  const summary = useCashSummary(hiddenAccountIds);
  const allAccounts = useAllCashAccounts();

  return (
    <>
      {summary.isPending ? <SummaryCardSkeleton stats /> : null}
      {summary.isError ? <ErrorState error={summary.error} onRetry={summary.refetch} /> : null}
      {summary.isSuccess ? <BalanceSummary summary={summary.data} /> : null}
      <ActivityCard excludeAccountId={hiddenAccountIds} />
      <SubscriptionsRow hide={hiddenAccountIds} />
      <AccountList
        accounts={accounts}
        filterAccountIds={(allAccounts.data ?? accounts).map((account) => account.id)}
        hiddenAccountIds={hiddenAccountIds}
        onToggleAccount={(accountId) => {
          setHiddenAccountIds((current) =>
            current.includes(accountId)
              ? current.filter((id) => id !== accountId)
              : [...current, accountId],
          );
        }}
        hasMore={hasMore}
        loadingMore={loadingMore}
        onLoadMore={onLoadMore}
      />
    </>
  );
}
