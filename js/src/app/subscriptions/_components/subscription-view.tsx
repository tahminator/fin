import { useLocation, useNavigate } from "react-router";

import { RemoveSubscriptionRow } from "@/app/subscriptions/_components/remove-subscription-row";
import { SubscriptionCharges } from "@/app/subscriptions/_components/subscription-charges";
import { SubscriptionDetails } from "@/app/subscriptions/_components/subscription-details";
import { SubscriptionFallback } from "@/app/subscriptions/_components/subscription-fallback";
import { DetailPanel } from "@/components/detail-panel";
import { useDetailTitle } from "@/lib/hooks/use-detail-title";
import { useSubscription } from "@/lib/queries/subscriptions";
import { hideSearchParams } from "@/lib/search-params";

export function SubscriptionView({
  subscriptionId,
  hide,
}: {
  subscriptionId: string;
  hide: string[];
}) {
  const subscription = useSubscription(subscriptionId);
  const navigate = useNavigate();
  const location = useLocation();
  const fallbackTitle = useDetailTitle("Subscription");
  const back = { pathname: "/subscriptions", search: hideSearchParams(hide).toString() };

  return (
    <DetailPanel
      title={subscription.data?.name ?? fallbackTitle}
      backLabel="Subscriptions"
      backTo={back}
    >
      {subscription.isSuccess ? (
        <>
          <SubscriptionDetails subscription={subscription.data} />
          <SubscriptionCharges subscriptionId={subscriptionId} />
          <RemoveSubscriptionRow
            subscriptionId={subscriptionId}
            onRemoved={() => {
              if (location.key === "default") {
                void navigate(back, { replace: true, preventScrollReset: true });
              } else {
                void navigate(-1);
              }
            }}
          />
        </>
      ) : (
        <SubscriptionFallback error={subscription.error} onRetry={subscription.refetch} />
      )}
    </DetailPanel>
  );
}
