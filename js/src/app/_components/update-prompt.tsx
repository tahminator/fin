import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { useAppUpdate } from "@/lib/hooks/use-app-update";

export function UpdatePrompt() {
  const { needRefresh, dismiss, reload } = useAppUpdate();

  return (
    <AlertDialog
      open={needRefresh}
      onOpenChange={(open) => {
        if (!open) {
          dismiss();
        }
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>New version available</AlertDialogTitle>
          <AlertDialogDescription>
            Reload fin to start using the latest version.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Later</AlertDialogCancel>
          <AlertDialogAction
            onClick={(event) => {
              event.preventDefault();
              reload();
            }}
          >
            Reload
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
