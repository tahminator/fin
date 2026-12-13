import { ChevronRightIcon } from "lucide-react";
import { Link } from "react-router";

import { accountKind } from "@/app/connections/_components/account-labels";
import { accountPath } from "@/app/connections/_components/account-links";
import { AccountIcon } from "@/components/account-icon";
import { ListRow, ListRowLabel } from "@/components/list-section";
import { supportsCardArt } from "@/lib/card-art";
import { formatMoney } from "@/lib/format";
import type { Account } from "@/lib/types/api";

function accountLink(account: Account): string {
  return account.type === "investment"
    ? `/investments/accounts/${account.id}`
    : accountPath(account.id);
}

function AccountArtwork({ account }: { account: Account }) {
  if (supportsCardArt(account) && account.cardArtUrl !== null) {
    return <AccountIcon account={account} className="h-6.5 w-10 rounded-[3px]" />;
  }

  return (
    <span className="flex size-8 items-center justify-center rounded-full bg-secondary text-muted-foreground">
      <AccountIcon account={account} className="size-5" />
    </span>
  );
}

export function ConnectionAccountRow({ account }: { account: Account }) {
  return (
    <ListRow className="p-0 not-first:before:left-17">
      <Link
        to={accountLink(account)}
        state={{ title: account.name }}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
      >
        <span className="flex w-10 shrink-0 items-center justify-center">
          <AccountArtwork account={account} />
        </span>
        <ListRowLabel
          title={
            <>
              {account.name}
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
