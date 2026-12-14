import { Trash2Icon } from "lucide-react";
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
import { useClearAccountImport } from "@/lib/queries/accounts";

export function ClearImportButton({ accountId }: { accountId: string }) {
  const clear = useClearAccountImport();

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button
          size="icon"
          variant="ghost"
          className="text-destructive"
          disabled={clear.isPending}
          aria-label="Remove imported transactions"
        >
          {clear.isPending ? <Spinner /> : <Trash2Icon />}
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove imported transactions?</AlertDialogTitle>
          <AlertDialogDescription>
            This deletes every transaction you imported into this account. Transactions from the
            bank sync stay.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              clear.mutate(
                { params: { path: { accountId } } },
                {
                  onSuccess: (result) => {
                    toast.success(
                      `Removed ${result.deleted.toLocaleString()} imported transactions.`,
                    );
                  },
                  onError: (error) => {
                    toast.error(errorMessage(error));
                  },
                },
              );
            }}
          >
            Remove
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
