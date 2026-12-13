import { toast } from "sonner";

import { ListRow, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage } from "@/lib/errors";
import { useRemoveSubscription } from "@/lib/queries/subscriptions";

interface RemoveSubscriptionRowProps {
  subscriptionId: string;
  onRemoved: () => void;
}

export function RemoveSubscriptionRow({ subscriptionId, onRemoved }: RemoveSubscriptionRowProps) {
  const remove = useRemoveSubscription();

  return (
    <ListSection>
      <ListRow className="p-0">
        <Button
          variant="ghost"
          className="h-13 w-full rounded-none text-destructive hover:bg-transparent active:bg-fill"
          disabled={remove.isPending}
          onClick={() => {
            remove.mutate(
              { params: { path: { subscriptionId } } },
              {
                onSuccess: onRemoved,
                onError: (error) => {
                  toast.error("Couldn’t remove the subscription", {
                    description: errorMessage(error),
                  });
                },
              },
            );
          }}
        >
          {remove.isPending ? <Spinner /> : null}
          Not a subscription
        </Button>
      </ListRow>
    </ListSection>
  );
}
