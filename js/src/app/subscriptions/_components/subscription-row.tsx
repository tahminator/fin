import { Link } from "react-router";

import { AccountLogo } from "@/components/account-logo";
import { InstitutionLogo } from "@/components/institution-logo";
import { ListRow, ListRowLabel } from "@/components/list-section";
import { formatFrequency, formatMoney } from "@/lib/format";
import { hideSearchParams } from "@/lib/search-params";
import type { Account, Subscription } from "@/lib/types/api";

interface SubscriptionRowProps {
  subscription: Subscription;
  account: Account | undefined;
  hide: string[];
}

export function SubscriptionRow({ subscription, account, hide }: SubscriptionRowProps) {
  return (
    <ListRow className="p-0 not-first:before:left-17">
      <Link
        to={{
          pathname: `/subscriptions/${subscription.id}`,
          search: hideSearchParams(hide).toString(),
        }}
        state={{ title: subscription.name }}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 outline-none focus-visible:bg-accent active:bg-fill"
      >
        <span className="flex w-10 shrink-0 items-center justify-center">
          {account === undefined ? (
            <InstitutionLogo url={null} />
          ) : (
            <AccountLogo account={account} />
          )}
        </span>
        <ListRowLabel
          title={subscription.name}
          subtitle={formatFrequency(subscription.frequency)}
        />
        <p className="shrink-0 type-body tabular-nums">
          {formatMoney(subscription.amount.replace(/^-/u, ""), subscription.currency)}
        </p>
      </Link>
    </ListRow>
  );
}
