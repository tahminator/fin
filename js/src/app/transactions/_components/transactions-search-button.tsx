import { SearchIcon, XIcon } from "lucide-react";
import { Link, useSearchParams } from "react-router";

import { Button } from "@/components/ui/button";
import { transactionSearchKeys } from "@/lib/transaction-search";

export function TransactionsSearchButton({ open }: { open: boolean }) {
  const [searchParams] = useSearchParams();
  const params = new URLSearchParams(searchParams);

  if (open) {
    params.delete("searching");

    for (const key of transactionSearchKeys) {
      params.delete(key);
    }
  } else {
    params.set("searching", "1");
  }

  return (
    <Button variant="outline" size="icon-sm" asChild>
      <Link
        to={{ search: params.toString() }}
        replace
        aria-label={open ? "Close search" : "Search transactions"}
      >
        {open ? <XIcon /> : <SearchIcon />}
      </Link>
    </Button>
  );
}
