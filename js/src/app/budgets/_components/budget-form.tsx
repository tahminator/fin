import { useState } from "react";
import type { ReactNode } from "react";

import { categoryValue, parseBudget } from "@/app/budgets/_components/budget-fields";
import { CategoryField } from "@/app/budgets/_components/budget-selects";
import { PeriodField } from "@/app/budgets/_components/period-field";
import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Spinner } from "@/components/ui/spinner";
import type { BudgetBody } from "@/lib/types/api";

interface BudgetFormProps {
  defaults: BudgetBody;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  secondaryAction?: ReactNode;
  onSubmit: (body: BudgetBody) => void;
}

export function BudgetForm({
  defaults,
  pending,
  error,
  submitLabel,
  secondaryAction,
  onSubmit,
}: BudgetFormProps) {
  const [invalid, setInvalid] = useState<Error | null>(null);
  const shownError = invalid ?? error;

  return (
    <form
      className="flex flex-col gap-4"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();

        const parsed = parseBudget(new FormData(event.currentTarget));

        if (parsed instanceof Error) {
          setInvalid(parsed);

          return;
        }

        setInvalid(null);
        onSubmit(parsed);
      }}
    >
      <CategoryField defaultValue={categoryValue(defaults)} />
      <PeriodField defaultValue={defaults.period} />
      <div className="grid grid-cols-[1fr_6rem] gap-3">
        <TextField
          label="Amount"
          name="amount"
          inputMode="decimal"
          placeholder="500.00"
          defaultValue={defaults.amount}
          autoComplete="off"
          required
        />
        <TextField
          label="Currency"
          name="currency"
          defaultValue={defaults.currency}
          maxLength={3}
          autoCapitalize="characters"
          autoComplete="off"
          spellCheck={false}
          required
        />
      </div>
      {shownError === null ? null : (
        <FormError title="Couldn’t save this budget" error={shownError} />
      )}
      <DialogFooter>
        {secondaryAction}
        <DialogClose asChild>
          <Button type="button" variant="outline">
            Cancel
          </Button>
        </DialogClose>
        <Button type="submit" disabled={pending}>
          {pending ? <Spinner /> : null}
          {submitLabel}
        </Button>
      </DialogFooter>
    </form>
  );
}
