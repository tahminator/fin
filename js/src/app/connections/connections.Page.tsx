import { Outlet } from "react-router";

import { AppVersion } from "@/app/connections/_components/app-version";
import { ConnectBankButton } from "@/app/connections/_components/connect-bank-button";
import {
  ConnectionList,
  ConnectionListSkeleton,
} from "@/app/connections/_components/connection-list";
import { ConnectionUsage } from "@/app/connections/_components/connection-usage";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { useConnections } from "@/lib/queries/connections";

function ConnectionResults() {
  const connections = useConnections();

  if (connections.isPending) {
    return <ConnectionListSkeleton />;
  }

  if (connections.isError) {
    return <ErrorState error={connections.error} onRetry={connections.refetch} />;
  }

  if (connections.data.length === 0) {
    return (
      <EmptyState
        title="No banks connected"
        description="Use Connect bank to link your first institution."
      />
    );
  }

  return (
    <ConnectionList
      connections={connections.data}
      hasMore={connections.hasNextPage}
      loadingMore={connections.isFetchingNextPage}
      onLoadMore={connections.fetchNextPage}
    />
  );
}

export function ConnectionsPage() {
  return (
    <>
      <PageHeader title="Connections" actions={<ConnectBankButton />} />
      <ConnectionUsage />
      <ConnectionResults />
      <AppVersion />
      <Outlet />
    </>
  );
}
