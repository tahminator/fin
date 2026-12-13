import { Outlet, useSearchParams } from "react-router";
import { z } from "zod";

import { SubscriptionList } from "@/app/subscriptions/_components/subscription-list";
import { DetailPanel } from "@/components/detail-panel";

const hideSchema = z.array(z.uuid());

export function SubscriptionsPage() {
  const [searchParams] = useSearchParams();
  const parsed = hideSchema.safeParse(searchParams.getAll("hide"));
  const hide = parsed.success ? parsed.data : [];

  return (
    <>
      <DetailPanel title="Subscriptions" backLabel="Home" backTo="/">
        <SubscriptionList hide={hide} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
