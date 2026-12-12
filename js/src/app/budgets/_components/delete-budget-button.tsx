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
import { useDeleteBudget } from "@/lib/queries/budgets";

interface DeleteBudgetButtonProps {
  budgetId: string;
  name: string;
  onDeleted: () => void;
}

export function DeleteBudgetButton({ budgetId, name, onDeleted }: DeleteBudgetButtonProps) {
  const remove = useDeleteBudget();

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
          <AlertDialogTitle>Delete the {name} budget?</AlertDialogTitle>
          <AlertDialogDescription>
            Its progress and alerts are removed. Your transactions aren’t affected.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              const deleting = remove
                .mutateAsync({ params: { path: { budgetId } } })
                .then(onDeleted);

              toast.promise(deleting, {
                loading: `Deleting ${name} budget…`,
                success: `${name} budget deleted`,
                error: (error: unknown) => errorMessage(error),
              });
            }}
          >
            Delete
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
