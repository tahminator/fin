import { useId } from "react";
import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { Switch } from "@/components/ui/switch";
import { errorMessage } from "@/lib/errors";
import { useSetTransactionExcluded } from "@/lib/queries/transactions";
import type { TransactionDetail } from "@/lib/types/api";

export function TransactionPaidBackSwitch({ transaction }: { transaction: TransactionDetail }) {
  const id = useId();
  const setExcluded = useSetTransactionExcluded();

  return (
    <ListRow>
      <label htmlFor={id} className="min-w-0 flex-1">
        <ListRowLabel
          title="Paid back"
          subtitle={transaction.excluded ? "Not counted in spending or budgets" : undefined}
        />
      </label>
      <Switch
        id={id}
        checked={transaction.excluded}
        disabled={setExcluded.isPending}
        onCheckedChange={(excluded) => {
          setExcluded.mutate(
            { params: { path: { transactionId: transaction.id } }, body: { excluded } },
            {
              onError: (error) => {
                toast.error("Couldn’t update the transaction", {
                  description: errorMessage(error),
                });
              },
            },
          );
        }}
      />
    </ListRow>
  );
}
