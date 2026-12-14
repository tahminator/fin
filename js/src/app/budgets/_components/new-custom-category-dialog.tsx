import { useState } from "react";
import type { ReactNode } from "react";

import { CustomCategoryForm } from "@/app/budgets/_components/custom-category-form";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { useCreateCustomCategory } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

interface NewCustomCategoryDialogProps {
  children: ReactNode;
  onCreated?: (category: CustomCategory) => void;
}

export function NewCustomCategoryDialog({ children, onCreated }: NewCustomCategoryDialogProps) {
  const [open, setOpen] = useState(false);
  const create = useCreateCustomCategory();

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        create.reset();
      }}
    >
      <DialogTrigger asChild>{children}</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New category</DialogTitle>
          <DialogDescription>
            Your own category inside a bank category. Its spending counts toward both.
          </DialogDescription>
        </DialogHeader>
        <CustomCategoryForm
          defaults={{ name: "", parent: "OTHER", keywords: [] }}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Create"
          onSubmit={(body) => {
            create.mutate(
              { body },
              {
                onSuccess: (category) => {
                  setOpen(false);
                  onCreated?.(category);
                },
              },
            );
          }}
        />
      </DialogContent>
    </Dialog>
  );
}
