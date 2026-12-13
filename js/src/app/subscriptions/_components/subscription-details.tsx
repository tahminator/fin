import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatDate, formatFrequency, formatMoney } from "@/lib/format";
import type { Subscription } from "@/lib/types/api";

export function SubscriptionDetails({ subscription }: { subscription: Subscription }) {
  const nextOn = subscription.active ? subscription.nextOn : null;

  return (
    <ListSection>
      <ListRow>
        <ListRowLabel title="Amount" />
        <p className="shrink-0 type-body tabular-nums">
          {formatMoney(subscription.amount.replace(/^-/u, ""), subscription.currency)}
        </p>
      </ListRow>
      <ListRow>
        <ListRowLabel title="Frequency" />
        <p className="type-body text-muted-foreground">{formatFrequency(subscription.frequency)}</p>
      </ListRow>
      {nextOn === null ? (
        <ListRow>
          <ListRowLabel title="Last charge" />
          <p className="type-body text-muted-foreground">{formatDate(subscription.lastOn)}</p>
        </ListRow>
      ) : (
        <ListRow>
          <ListRowLabel title="Next charge" />
          <p className="type-body text-muted-foreground">{formatDate(nextOn)}</p>
        </ListRow>
      )}
    </ListSection>
  );
}
