import { AccountList } from "@/app/_components/home/account-list";
import { ActivityCard } from "@/app/_components/home/activity-card";
import { BalanceSummary } from "@/app/_components/home/balance-summary";
import { SubscriptionsRow } from "@/app/_components/home/subscriptions-row";
import { ErrorState } from "@/components/error-state";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { useHiddenAccounts } from "@/lib/hooks/use-hidden-accounts";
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
  const { hidden: hiddenAccountIds, toggle } = useHiddenAccounts();
  const summary = useCashSummary(hiddenAccountIds);
  const allAccounts = useAllCashAccounts();

  return (
    <>
      {summary.isPending ? <SummaryCardSkeleton stats change chart="area" rangePicker /> : null}
      {summary.isError ? <ErrorState error={summary.error} onRetry={summary.refetch} /> : null}
      {summary.isSuccess ? <BalanceSummary summary={summary.data} hide={hiddenAccountIds} /> : null}
      <ActivityCard excludeAccountId={hiddenAccountIds} />
      <SubscriptionsRow hide={hiddenAccountIds} />
      <AccountList
        accounts={accounts}
        filterAccountIds={(allAccounts.data ?? accounts).map((account) => account.id)}
        hiddenAccountIds={hiddenAccountIds}
        onToggleAccount={toggle}
        hasMore={hasMore}
        loadingMore={loadingMore}
        onLoadMore={onLoadMore}
      />
    </>
  );
}
