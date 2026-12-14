import { useState } from "react";
import type { ReactNode } from "react";

import { BudgetForm } from "@/app/budgets/_components/budget-form";
import { DeleteBudgetButton } from "@/app/budgets/_components/delete-budget-button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { formatAmountInput, formatBudgetName, formatPeriod } from "@/lib/format";
import { useUpdateBudget } from "@/lib/queries/budgets";
import type { Budget } from "@/lib/types/api";

interface EditBudgetDialogProps {
  budget: Budget;
  children: ReactNode;
  onDeleted?: () => void;
}

export function EditBudgetDialog({ budget, children, onDeleted }: EditBudgetDialogProps) {
  const [open, setOpen] = useState(false);
  const update = useUpdateBudget();
  const name = formatBudgetName(budget);

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        update.reset();
      }}
    >
      <DialogTrigger asChild>{children}</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Edit budget</DialogTitle>
          <DialogDescription>
            {name} · {formatPeriod(budget.period)}
          </DialogDescription>
        </DialogHeader>
        <BudgetForm
          defaults={{
            category: budget.category,
            customCategoryId: budget.customCategoryId,
            period: budget.period,
            amount: formatAmountInput(budget.amount),
            currency: budget.currency,
          }}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          secondaryAction={
            <DeleteBudgetButton
              budgetId={budget.id}
              name={name}
              onDeleted={() => {
                setOpen(false);
                onDeleted?.();
              }}
            />
          }
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { budgetId: budget.id } }, body },
              {
                onSuccess: () => {
                  setOpen(false);
                },
              },
            );
          }}
        />
      </DialogContent>
    </Dialog>
  );
}
