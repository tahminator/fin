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
import { useDeleteAllowedUser } from "@/lib/queries/admin-users";
import type { AllowedUser } from "@/lib/types/api";

export function DeleteUserButton({ user }: { user: AllowedUser }) {
  const remove = useDeleteAllowedUser();

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button
          size="icon-sm"
          variant="ghost"
          className="text-destructive"
          disabled={remove.isPending}
          aria-label={`Remove ${user.email}`}
        >
          {remove.isPending ? <Spinner /> : <Trash2Icon />}
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove {user.email}?</AlertDialogTitle>
          <AlertDialogDescription>
            They lose access to fin, and all of their banks, transactions and connected apps are
            removed. This can’t be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              toast.promise(remove.mutateAsync({ params: { path: { userId: user.id } } }), {
                loading: `Removing ${user.email}…`,
                success: `${user.email} removed`,
                error: (error: unknown) => errorMessage(error),
              });
            }}
          >
            Remove
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
