import { SubscriptionRow } from "@/app/subscriptions/_components/subscription-row";
import { ListSection } from "@/components/list-section";
import { Card, CardContent } from "@/components/ui/card";
import { formatMoney } from "@/lib/format";
import type { Account, CurrencySubscriptions } from "@/lib/types/api";

interface CurrencyListProps {
  subscriptions: CurrencySubscriptions;
  accountsById: ReadonlyMap<string, Account>;
  hide: string[];
  showCurrency: boolean;
}

export function CurrencyList({
  subscriptions,
  accountsById,
  hide,
  showCurrency,
}: CurrencyListProps) {
  return (
    <section aria-label={subscriptions.currency} className="flex flex-col gap-6">
      <Card>
        <CardContent>
          <p className="type-title2 font-bold tabular-nums">
            {formatMoney(subscriptions.monthlyTotal, subscriptions.currency)}
            <span className="type-body font-normal text-muted-foreground">/mo</span>
          </p>
        </CardContent>
      </Card>
      {subscriptions.active.length === 0 ? null : (
        <ListSection
          header={showCurrency ? subscriptions.currency : undefined}
          label="Active subscriptions"
        >
          {subscriptions.active.map((subscription) => (
            <SubscriptionRow
              key={subscription.id}
              subscription={subscription}
              account={accountsById.get(subscription.accountId)}
              hide={hide}
            />
          ))}
        </ListSection>
      )}
      {subscriptions.stopped.length === 0 ? null : (
        <ListSection header="Stopped" label="Stopped subscriptions">
          {subscriptions.stopped.map((subscription) => (
            <SubscriptionRow
              key={subscription.id}
              subscription={subscription}
              account={accountsById.get(subscription.accountId)}
              hide={hide}
            />
          ))}
        </ListSection>
      )}
    </section>
  );
}
