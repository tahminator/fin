import { ChevronRightIcon, RepeatIcon } from "lucide-react";
import { Link } from "react-router";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatMoney } from "@/lib/format";
import { useSubscriptions } from "@/lib/queries/subscriptions";
import { hideSearchParams } from "@/lib/search-params";

export function SubscriptionsRow({ hide }: { hide: string[] }) {
  const subscriptions = useSubscriptions(hide);
  const currencies = (subscriptions.data?.currencies ?? []).filter(
    (currency) => currency.active.length > 0,
  );

  if (currencies.length === 0) {
    return null;
  }

  return (
    <ListSection>
      <ListRow className="p-0">
        <Link
          to={{ pathname: "/subscriptions", search: hideSearchParams(hide).toString() }}
          preventScrollReset
          className="flex min-h-13 w-full items-center gap-3 px-4 py-2 outline-none focus-visible:bg-accent active:bg-fill"
        >
          <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5">
            <RepeatIcon />
          </span>
          <ListRowLabel title="Subscriptions" />
          <p className="shrink-0 type-body text-muted-foreground tabular-nums">
            {currencies
              .map((currency) => `${formatMoney(currency.monthlyTotal, currency.currency)}/mo`)
              .join(" · ")}
          </p>
          <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        </Link>
      </ListRow>
    </ListSection>
  );
}
