import { PlusIcon } from "lucide-react";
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
import { useCreateAllowedUser } from "@/lib/queries/admin-users";

export function AddUserDialog({ size = "icon" }: { size?: "icon" | "default" }) {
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
        <Button size={size} aria-label="Add user">
          <PlusIcon />
          {size === "default" && "Add user"}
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
