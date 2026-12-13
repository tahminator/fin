import { AccountBalances } from "@/app/connections/_components/account-balances";
import { AccountDetails } from "@/app/connections/_components/account-details";
import { AccountHero } from "@/app/connections/_components/account-hero";
import { AccountReauthNotice } from "@/app/connections/_components/account-reauth-notice";
import { AccountRecentTransactions } from "@/app/connections/_components/account-recent-transactions";
import { ErrorState } from "@/components/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import { useAccount } from "@/lib/queries/accounts";
import { useConnections } from "@/lib/queries/connections";
import type { Connection } from "@/lib/types/api";

function AccountViewSkeleton() {
  return (
    <div className="flex flex-col items-center gap-4 px-4 pt-2" aria-label="Loading account">
      <Skeleton className="aspect-[1.586] w-3/5 max-w-72 rounded-xl" />
      <Skeleton className="h-7 w-48" />
      <Skeleton className="h-4 w-36" />
    </div>
  );
}

function findConnection(
  connections: Connection[] | undefined,
  connectionId: string,
): Connection | undefined {
  return connections?.find((connection) => connection.id === connectionId);
}

export function AccountView({ accountId }: { accountId: string }) {
  const account = useAccount(accountId);
  const connections = useConnections();

  if (account.isPending) {
    return <AccountViewSkeleton />;
  }

  if (account.isError) {
    return <ErrorState error={account.error} onRetry={account.refetch} />;
  }

  const { data } = account;
  const connection = findConnection(connections.data, data.connectionId);

  return (
    <>
      <AccountHero account={data} />
      {connection?.status === "needs_reauth" ? (
        <AccountReauthNotice connectionId={connection.id} />
      ) : null}
      <AccountBalances account={data} />
      <AccountRecentTransactions accountId={data.id} />
      <AccountDetails account={data} connection={connection} />
    </>
  );
}
