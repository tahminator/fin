import { Link, Outlet, useSearchParams } from "react-router";
import { z } from "zod";

import { TransactionMapView } from "@/app/transactions/_components/transaction-map-view";
import { TransactionResults } from "@/app/transactions/_components/transaction-results";
import { TransactionsFilter } from "@/app/transactions/_components/transactions-filter";
import { TransactionsViewToggle } from "@/app/transactions/_components/transactions-view-toggle";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { Button } from "@/components/ui/button";
import { hideSearchParams } from "@/lib/search-params";

const transactionsSearchSchema = z.object({
  accountId: z.uuid().optional(),
  hide: z.array(z.uuid()).default([]),
  view: z.enum(["list", "map"]),
});

function allAccountsSearch(hide: string[], view: "list" | "map"): string {
  const params = hideSearchParams(hide);

  if (view === "map") {
    params.set("view", "map");
  }

  return params.toString();
}

export function TransactionsPage() {
  const [searchParams] = useSearchParams();
  const search = transactionsSearchSchema.safeParse({
    accountId: searchParams.get("accountId") ?? undefined,
    hide: searchParams.getAll("hide"),
    view: searchParams.get("view") === "map" ? "map" : "list",
  });

  if (!search.success) {
    return (
      <>
        <PageHeader title="Transactions" />
        <EmptyState
          title="Invalid account filter"
          action={
            <Button variant="outline" asChild>
              <Link to="/transactions">All accounts</Link>
            </Button>
          }
        />
      </>
    );
  }

  const { accountId, hide, view } = search.data;

  return (
    <>
      <PageHeader
        title="Transactions"
        actions={
          <>
            <TransactionsViewToggle view={view} />
            {accountId === undefined ? (
              <TransactionsFilter />
            ) : (
              <Button variant="outline" size="sm" asChild>
                <Link to={{ pathname: "/transactions", search: allAccountsSearch(hide, view) }}>
                  All accounts
                </Link>
              </Button>
            )}
          </>
        }
      />
      {view === "map" ? (
        <TransactionMapView accountId={accountId} excludeAccountId={hide} />
      ) : (
        <TransactionResults accountId={accountId} excludeAccountId={hide} />
      )}
      <Outlet />
    </>
  );
}
