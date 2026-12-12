import { useState } from "react";
import type { ReactNode } from "react";
import { toast } from "sonner";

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
import { formatAmountInput, formatCategory, formatPeriod } from "@/lib/format";
import { useUpdateBudget } from "@/lib/queries/budgets";
import type { Budget } from "@/lib/types/api";

interface EditBudgetDialogProps {
  budget: Budget;
  children: ReactNode;
}

export function EditBudgetDialog({ budget, children }: EditBudgetDialogProps) {
  const [open, setOpen] = useState(false);
  const update = useUpdateBudget();
  const name = formatCategory(budget.category);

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
              }}
            />
          }
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { budgetId: budget.id } }, body },
              {
                onSuccess: (saved) => {
                  toast.success(`${formatCategory(saved.category)} budget updated`);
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
