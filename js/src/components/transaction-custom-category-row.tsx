import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@/components/list-section";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { errorMessage } from "@/lib/errors";
import {
  useCustomCategories,
  useSetTransactionCustomCategory,
} from "@/lib/queries/custom-categories";
import type { TransactionDetail } from "@/lib/types/api";

const none = "NONE";
const automatic = "AUTO";

function subtitle(transaction: TransactionDetail): string | undefined {
  if (transaction.customCategoryManual) {
    return "Chosen by you";
  }

  return transaction.customCategoryId === null ? undefined : "From a keyword rule";
}

export function TransactionCustomCategoryRow({ transaction }: { transaction: TransactionDetail }) {
  const categories = useCustomCategories();
  const setCategory = useSetTransactionCustomCategory();

  if (!categories.isSuccess || categories.data.length === 0) {
    return null;
  }

  return (
    <ListRow>
      <ListRowLabel title="My category" subtitle={subtitle(transaction)} />
      <Select
        value={transaction.customCategoryId ?? none}
        disabled={setCategory.isPending}
        onValueChange={(value) => {
          const body =
            value === automatic
              ? { customCategoryId: null, automatic: true }
              : { customCategoryId: value === none ? null : value };

          setCategory.mutate(
            { params: { path: { transactionId: transaction.id } }, body },
            {
              onError: (error) => {
                toast.error("Couldn't change the category", { description: errorMessage(error) });
              },
            },
          );
        }}
      >
        <SelectTrigger aria-label="My category" className="w-auto max-w-[60%] bg-transparent pr-0">
          <SelectValue />
        </SelectTrigger>
        <SelectContent align="end">
          {transaction.customCategoryManual ? (
            <>
              <SelectItem value={automatic}>Use keyword rules</SelectItem>
              <SelectSeparator />
            </>
          ) : null}
          <SelectItem value={none}>None</SelectItem>
          {categories.data.map((category) => (
            <SelectItem key={category.id} value={category.id}>
              {category.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </ListRow>
  );
}
