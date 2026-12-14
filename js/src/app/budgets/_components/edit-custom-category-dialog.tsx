import { useState } from "react";
import type { ReactNode } from "react";

import { CustomCategoryForm } from "@/app/budgets/_components/custom-category-form";
import { DeleteCustomCategoryButton } from "@/app/budgets/_components/delete-custom-category-button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { formatCategory } from "@/lib/format";
import { useUpdateCustomCategory } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

interface EditCustomCategoryDialogProps {
  category: CustomCategory;
  children: ReactNode;
}

export function EditCustomCategoryDialog({ category, children }: EditCustomCategoryDialogProps) {
  const [open, setOpen] = useState(false);
  const update = useUpdateCustomCategory();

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
          <DialogTitle>Edit category</DialogTitle>
          <DialogDescription>
            {category.name} · in {formatCategory(category.parent)}
          </DialogDescription>
        </DialogHeader>
        <CustomCategoryForm
          defaults={{ name: category.name, parent: category.parent, keywords: category.keywords }}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          secondaryAction={
            <DeleteCustomCategoryButton
              category={category}
              onDeleted={() => {
                setOpen(false);
              }}
            />
          }
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { categoryId: category.id } }, body },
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
