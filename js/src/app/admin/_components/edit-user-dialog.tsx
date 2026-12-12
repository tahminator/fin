import { PencilIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { AllowedUserForm } from "@/app/admin/_components/allowed-user-form";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { useUpdateAllowedUser } from "@/lib/queries/admin-users";
import type { AllowedUser } from "@/lib/types/api";

interface EditUserDialogProps {
  user: AllowedUser;
  isSelf: boolean;
}

export function EditUserDialog({ user, isSelf }: EditUserDialogProps) {
  const [open, setOpen] = useState(false);
  const update = useUpdateAllowedUser();

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        update.reset();
      }}
    >
      <DialogTrigger asChild>
        <Button size="icon-sm" variant="ghost" aria-label={`Edit ${user.email}`}>
          <PencilIcon />
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Edit user</DialogTitle>
          <DialogDescription>{user.name ?? user.email}</DialogDescription>
        </DialogHeader>
        <AllowedUserForm
          defaults={{ email: user.email, isAdmin: user.isAdmin }}
          emailLocked={user.signedIn}
          adminLocked={isSelf}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { userId: user.id } }, body },
              {
                onSuccess: (saved) => {
                  toast.success(`${saved.email} updated`);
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
