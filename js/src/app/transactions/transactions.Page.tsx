import { Link, Outlet, useSearchParams } from "react-router";
import { z } from "zod";

import { TransactionMapView } from "@/app/transactions/_components/transaction-map-view";
import { TransactionResults } from "@/app/transactions/_components/transaction-results";
import { TransactionSearchForm } from "@/app/transactions/_components/transaction-search-form";
import { TransactionsActions } from "@/app/transactions/_components/transactions-actions";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { Button } from "@/components/ui/button";
import { isSearching, readTransactionSearch } from "@/lib/transaction-search";

const transactionsSearchSchema = z.object({
  accountId: z.uuid().optional(),
  hide: z.array(z.uuid()).default([]),
  view: z.enum(["list", "map"]),
});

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
  const filters = readTransactionSearch(searchParams);
  const searchOpen = view === "list" && (searchParams.has("searching") || isSearching(filters));

  return (
    <>
      <PageHeader
        title="Transactions"
        actions={
          <TransactionsActions
            accountId={accountId}
            hide={hide}
            view={view}
            searchOpen={searchOpen}
          />
        }
      />
      {searchOpen ? <TransactionSearchForm search={filters} /> : null}
      {view === "map" ? (
        <TransactionMapView accountId={accountId} excludeAccountId={hide} />
      ) : (
        <TransactionResults accountId={accountId} excludeAccountId={hide} search={filters} />
      )}
      <Outlet />
    </>
  );
}
