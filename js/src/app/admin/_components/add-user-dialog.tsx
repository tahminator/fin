import { PlusIcon } from "lucide-react";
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
import { useCreateAllowedUser } from "@/lib/queries/admin-users";

export function AddUserDialog() {
  const [open, setOpen] = useState(false);
  const create = useCreateAllowedUser();

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        create.reset();
      }}
    >
      <DialogTrigger asChild>
        <Button size="sm">
          <PlusIcon />
          Add user
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add user</DialogTitle>
          <DialogDescription>
            They can sign in with this Google account and then add their own Plaid and Alpaca keys.
          </DialogDescription>
        </DialogHeader>
        <AllowedUserForm
          defaults={{ email: "", isAdmin: false }}
          emailLocked={false}
          adminLocked={false}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Add user"
          onSubmit={(body) => {
            create.mutate(
              { body },
              {
                onSuccess: (user) => {
                  toast.success(`${user.email} can now sign in`);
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
