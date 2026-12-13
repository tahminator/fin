import { useId } from "react";
import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { Switch } from "@/components/ui/switch";
import { errorMessage } from "@/lib/errors";
import { useSetTransactionSubscription } from "@/lib/queries/transactions";
import type { TransactionDetail } from "@/lib/types/api";

export function TransactionSubscriptionSwitch({ transaction }: { transaction: TransactionDetail }) {
  const id = useId();
  const setSubscription = useSetTransactionSubscription();

  return (
    <ListRow>
      <label htmlFor={id} className="min-w-0 flex-1">
        <ListRowLabel title="Subscription" />
      </label>
      <Switch
        id={id}
        checked={transaction.subscriptionId !== null}
        disabled={setSubscription.isPending}
        onCheckedChange={(subscribed) => {
          setSubscription.mutate(
            { params: { path: { transactionId: transaction.id } }, body: { subscribed } },
            {
              onError: (error) => {
                toast.error(
                  subscribed ? "Couldn’t add the subscription" : "Couldn’t remove the subscription",
                  { description: errorMessage(error) },
                );
              },
            },
          );
        }}
      />
    </ListRow>
  );
}
