import { ChevronRightIcon } from "lucide-react";
import { Link } from "react-router";

import { accountKind } from "@/app/connections/_components/account-labels";
import { accountPath } from "@/app/connections/_components/account-links";
import { AccountLogo } from "@/components/account-logo";
import { ListRow, ListRowLabel } from "@/components/list-section";
import { formatMoney } from "@/lib/format";
import type { Account } from "@/lib/types/api";

function accountLink(account: Account): string {
  return account.type === "investment"
    ? `/investments/accounts/${account.id}`
    : accountPath(account.id);
}

export function ConnectionAccountRow({ account }: { account: Account }) {
  return (
    <ListRow className="p-0 not-first:before:left-17">
      <Link
        to={accountLink(account)}
        state={{ title: account.displayName }}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
      >
        <span className="flex w-10 shrink-0 items-center justify-center">
          <AccountLogo account={account} />
        </span>
        <ListRowLabel
          title={
            <>
              {account.displayName}
              {account.mask === null ? null : (
                <span className="text-muted-foreground"> ••{account.mask}</span>
              )}
            </>
          }
          subtitle={accountKind(account)}
        />
        <p className="shrink-0 type-body tabular-nums">
          {account.currentBalance === null
            ? "—"
            : formatMoney(account.currentBalance, account.currency)}
        </p>
        <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      </Link>
    </ListRow>
  );
}
