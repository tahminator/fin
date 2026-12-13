import { Outlet, useParams, useSearchParams } from "react-router";
import { z } from "zod";

import { SubscriptionView } from "@/app/subscriptions/_components/subscription-view";

const hideSchema = z.array(z.uuid());

export function SubscriptionPage() {
  const { subscriptionId = "" } = useParams();
  const [searchParams] = useSearchParams();
  const parsed = hideSchema.safeParse(searchParams.getAll("hide"));

  return (
    <>
      <SubscriptionView subscriptionId={subscriptionId} hide={parsed.success ? parsed.data : []} />
      <Outlet />
    </>
  );
}
