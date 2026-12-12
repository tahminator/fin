import { useOnceWhen } from "@/lib/hooks/use-once-when";
import { usePushStatus } from "@/lib/hooks/use-push-status";
import { getPushDevice, subscriptionBody } from "@/lib/pwa/push";
import { useSavePushSubscription } from "@/lib/queries/push";

export function usePushResync(): void {
  const status = usePushStatus();
  const save = useSavePushSubscription();

  useOnceWhen(status === "on", () => {
    const { subscription } = getPushDevice();

    if (subscription) {
      save.mutate({ body: subscriptionBody(subscription) });
    }
  });
}
