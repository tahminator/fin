import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { BudgetForm } from "@/app/budgets/_components/budget-form";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { formatCategory } from "@/lib/format";
import { useCreateBudget } from "@/lib/queries/budgets";

export function AddBudgetDialog({ size = "sm" }: { size?: "sm" | "default" }) {
  const [open, setOpen] = useState(false);
  const create = useCreateBudget();

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        create.reset();
      }}
    >
      <DialogTrigger asChild>
        <Button size={size}>
          <PlusIcon />
          Add budget
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add budget</DialogTitle>
          <DialogDescription>
            fin alerts you once per period when spending goes over this amount.
          </DialogDescription>
        </DialogHeader>
        <BudgetForm
          defaults={{ category: null, period: "monthly", amount: "", currency: "USD" }}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Add budget"
          onSubmit={(body) => {
            create.mutate(
              { body },
              {
                onSuccess: (budget) => {
                  toast.success(`${formatCategory(budget.category)} budget added`);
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
