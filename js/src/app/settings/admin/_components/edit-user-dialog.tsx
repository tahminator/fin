import { PencilIcon } from "lucide-react";
import { useState } from "react";

import { AllowedUserForm } from "@/app/settings/admin/_components/allowed-user-form";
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
        <Button size="icon" variant="outline" aria-label={`Edit ${user.email}`}>
          <PencilIcon />
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Edit user</DialogTitle>
          <DialogDescription>{user.name ?? user.email}</DialogDescription>
        </DialogHeader>
        <AllowedUserForm
          defaults={{
            email: user.email,
            isAdmin: user.isAdmin,
            connectionsLinked: user.connectionsLinked,
          }}
          emailLocked={user.signedIn}
          adminLocked={isSelf}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { userId: user.id } }, body },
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
