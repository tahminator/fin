import { Link } from "react-router";

import { TransactionsFilter } from "@/app/transactions/_components/transactions-filter";
import { TransactionsSearchButton } from "@/app/transactions/_components/transactions-search-button";
import { TransactionsViewToggle } from "@/app/transactions/_components/transactions-view-toggle";
import { Button } from "@/components/ui/button";
import { hideSearchParams } from "@/lib/search-params";

function allAccountsSearch(hide: string[], view: "list" | "map"): string {
  const params = hideSearchParams(hide);

  if (view === "map") {
    params.set("view", "map");
  }

  return params.toString();
}

interface TransactionsActionsProps {
  accountId: string | undefined;
  hide: string[];
  view: "list" | "map";
  searchOpen: boolean;
}

export function TransactionsActions({
  accountId,
  hide,
  view,
  searchOpen,
}: TransactionsActionsProps) {
  return (
    <>
      {view === "list" ? <TransactionsSearchButton open={searchOpen} /> : null}
      <TransactionsViewToggle view={view} />
      {accountId === undefined ? (
        <TransactionsFilter />
      ) : (
        <Button variant="outline" className="rounded-full" asChild>
          <Link to={{ pathname: "/transactions", search: allAccountsSearch(hide, view) }}>
            All accounts
          </Link>
        </Button>
      )}
    </>
  );
}
