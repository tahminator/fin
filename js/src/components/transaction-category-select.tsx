import { toast } from "sonner";

import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { nonSpendingCategories, spendingCategories, toTransactionCategory } from "@/lib/categories";
import { errorMessage } from "@/lib/errors";
import { formatCategory } from "@/lib/format";
import { useSetTransactionCategory } from "@/lib/queries/transactions";
import type { TransactionDetail } from "@/lib/types/api";

const bankCategory = "BANK";

export function TransactionCategorySelect({ transaction }: { transaction: TransactionDetail }) {
  const setCategory = useSetTransactionCategory();

  return (
    <Select
      value={transaction.category ?? ""}
      disabled={setCategory.isPending}
      onValueChange={(value) => {
        setCategory.mutate(
          {
            params: { path: { transactionId: transaction.id } },
            body: { category: value === bankCategory ? null : toTransactionCategory(value) },
          },
          {
            onError: (error) => {
              toast.error("Couldn't change the category", { description: errorMessage(error) });
            },
          },
        );
      }}
    >
      <SelectTrigger aria-label="Category" className="w-auto max-w-[60%] bg-transparent pr-0">
        <SelectValue placeholder="Choose" />
      </SelectTrigger>
      <SelectContent align="end">
        {transaction.categoryEdited ? (
          <>
            <SelectItem value={bankCategory}>Use the bank&rsquo;s category</SelectItem>
            <SelectSeparator />
          </>
        ) : null}
        <SelectGroup>
          <SelectLabel>Spending</SelectLabel>
          {spendingCategories.map((category) => (
            <SelectItem key={category} value={category}>
              {formatCategory(category)}
            </SelectItem>
          ))}
        </SelectGroup>
        <SelectSeparator />
        <SelectGroup>
          <SelectLabel>Not spending</SelectLabel>
          {nonSpendingCategories.map((category) => (
            <SelectItem key={category} value={category}>
              {formatCategory(category)}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  );
}
