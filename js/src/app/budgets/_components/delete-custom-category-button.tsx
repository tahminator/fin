import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage } from "@/lib/errors";
import { formatCategory } from "@/lib/format";
import { useDeleteCustomCategory } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

interface DeleteCustomCategoryButtonProps {
  category: CustomCategory;
  onDeleted: () => void;
}

export function DeleteCustomCategoryButton({
  category,
  onDeleted,
}: DeleteCustomCategoryButtonProps) {
  const remove = useDeleteCustomCategory();

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button
          type="button"
          variant="destructive"
          className="sm:mr-auto"
          disabled={remove.isPending}
        >
          {remove.isPending ? <Spinner /> : null}
          Delete
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete {category.name}?</AlertDialogTitle>
          <AlertDialogDescription>
            Its budgets are deleted too. Its transactions go back to their bank category, usually{" "}
            {formatCategory(category.parent)}.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              remove.mutate(
                { params: { path: { categoryId: category.id } } },
                {
                  onSuccess: onDeleted,
                  onError: (error) => {
                    toast.error(errorMessage(error));
                  },
                },
              );
            }}
          >
            Delete
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
