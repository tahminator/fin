import { useId } from "react";

import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Spinner } from "@/components/ui/spinner";
import { formText } from "@/lib/form-data";
import type { AllowedUserBody } from "@/lib/types/api";

interface AllowedUserFormProps {
  defaults: AllowedUserBody;
  emailLocked: boolean;
  adminLocked: boolean;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  onSubmit: (body: AllowedUserBody) => void;
}

export function AllowedUserForm({
  defaults,
  emailLocked,
  adminLocked,
  pending,
  error,
  submitLabel,
  onSubmit,
}: AllowedUserFormProps) {
  const adminId = useId();

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        const form = new FormData(event.currentTarget);

        onSubmit({
          email: emailLocked ? defaults.email : formText(form, "email"),
          isAdmin: adminLocked ? defaults.isAdmin : form.get("isAdmin") === "on",
        });
      }}
    >
      <TextField
        label="Google account email"
        name="email"
        type="email"
        defaultValue={defaults.email}
        required
        disabled={emailLocked}
        autoComplete="off"
        hint={emailLocked ? "The email can’t change after this user has signed in." : undefined}
      />
      <div className="flex flex-col gap-2">
        <div className="flex items-center gap-3">
          <Checkbox
            id={adminId}
            name="isAdmin"
            defaultChecked={defaults.isAdmin}
            disabled={adminLocked}
          />
          <Label htmlFor={adminId}>Admin</Label>
        </div>
        <p className="type-footnote text-muted-foreground">
          {adminLocked
            ? "You can’t remove your own admin access."
            : "Admins can add, edit and remove users."}
        </p>
      </div>
      {error === null ? null : <FormError title="Couldn’t save this user" error={error} />}
      <DialogFooter>
        <DialogClose asChild>
          <Button type="button" variant="outline">
            Cancel
          </Button>
        </DialogClose>
        <Button type="submit" disabled={pending}>
          {pending ? <Spinner /> : null}
          {submitLabel}
        </Button>
      </DialogFooter>
    </form>
  );
}
