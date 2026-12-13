import { Link, Outlet } from "react-router";

import { AccountsOverview } from "@/app/_components/home/accounts-overview";
import { ActivityCardSkeleton } from "@/app/_components/home/activity-skeleton";
import { AdminLink } from "@/app/_components/home/admin-link";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { ListSkeleton, LoadingRegion, SummaryCardSkeleton } from "@/components/skeletons";
import { Button } from "@/components/ui/button";
import { useCashAccounts } from "@/lib/queries/accounts";

function HomeContent() {
  const accounts = useCashAccounts();

  if (accounts.isPending) {
    return (
      <LoadingRegion label="Loading accounts">
        <SummaryCardSkeleton stats />
        <ActivityCardSkeleton />
        <ListSkeleton header rows={4} />
      </LoadingRegion>
    );
  }

  if (accounts.isError) {
    return <ErrorState error={accounts.error} onRetry={accounts.refetch} />;
  }

  if (accounts.data.length === 0) {
    return (
      <EmptyState
        title="No accounts yet"
        description="Connect a bank to see your balances here."
        action={
          <Button asChild>
            <Link to="/connections">Connect a bank</Link>
          </Button>
        }
      />
    );
  }

  return (
    <AccountsOverview
      accounts={accounts.data}
      hasMore={accounts.hasNextPage}
      loadingMore={accounts.isFetchingNextPage}
      onLoadMore={accounts.fetchNextPage}
    />
  );
}

export function HomePage() {
  return (
    <>
      <PageHeader title="Home" />
      <HomeContent />
      <AdminLink />
      <Outlet />
    </>
  );
}
