import { useState } from "react";
import type { ReactNode } from "react";

import { parseCustomCategory } from "@/app/budgets/_components/custom-category-fields";
import { ParentCategoryField } from "@/app/budgets/_components/parent-category-field";
import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Spinner } from "@/components/ui/spinner";
import type { CustomCategoryBody } from "@/lib/types/api";

interface CustomCategoryFormProps {
  defaults: CustomCategoryBody;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  secondaryAction?: ReactNode;
  onSubmit: (body: CustomCategoryBody) => void;
}

export function CustomCategoryForm({
  defaults,
  pending,
  error,
  submitLabel,
  secondaryAction,
  onSubmit,
}: CustomCategoryFormProps) {
  const [invalid, setInvalid] = useState<Error | null>(null);
  const shownError = invalid ?? error;

  return (
    <form
      className="flex flex-col gap-4"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        event.stopPropagation();

        const parsed = parseCustomCategory(new FormData(event.currentTarget));

        if (parsed instanceof Error) {
          setInvalid(parsed);

          return;
        }

        setInvalid(null);
        onSubmit(parsed);
      }}
    >
      <TextField
        label="Name"
        name="name"
        placeholder="Coffee"
        defaultValue={defaults.name}
        maxLength={40}
        autoComplete="off"
        required
      />
      <ParentCategoryField defaultValue={defaults.parent} />
      <TextField
        label="Merchant keywords"
        name="keywords"
        placeholder="starbucks, blue bottle"
        defaultValue={(defaults.keywords ?? []).join(", ")}
        autoComplete="off"
        autoCapitalize="none"
        spellCheck={false}
        hint="Separate with commas. Past and future transactions whose name or merchant contains one of these join this category. You can also pick it on any transaction."
      />
      {shownError === null ? null : (
        <FormError title="Couldn’t save this category" error={shownError} />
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
