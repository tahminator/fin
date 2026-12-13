import { useState } from "react";
import { toast } from "sonner";

import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Spinner } from "@/components/ui/spinner";
import { useDeleteAccount } from "@/lib/queries/me";

const phrase = "I want to delete my account";

function announceDeletion(unrevoked: string[]) {
  if (unrevoked.length === 0) {
    toast.success("Your account was deleted");

    return;
  }

  toast.warning("Your account was deleted", {
    description: `Plaid didn’t confirm removing ${unrevoked.join(", ")}. Remove them from your Plaid dashboard.`,
    duration: Number.POSITIVE_INFINITY,
    closeButton: true,
  });
}

export function DeleteAccountForm() {
  const [typed, setTyped] = useState("");
  const remove = useDeleteAccount();
  const confirmed = typed.trim() === phrase;

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        if (!confirmed || remove.isPending) {
          return;
        }

        remove.mutate(
          { body: { confirmation: typed.trim() } },
          {
            onSuccess: (data) => {
              announceDeletion(data.unrevokedInstitutions);
            },
          },
        );
      }}
    >
      <TextField
        label={`Type “${phrase}” to confirm`}
        value={typed}
        onChange={(event) => {
          setTyped(event.target.value);
        }}
        placeholder={phrase}
        autoComplete="off"
        autoCorrect="off"
        autoCapitalize="off"
        spellCheck={false}
        disabled={remove.isPending}
      />
      {remove.isError ? (
        <FormError title="Couldn’t delete your account" error={remove.error} />
      ) : null}
      <DialogFooter>
        <DialogClose asChild>
          <Button type="button" variant="outline" disabled={remove.isPending}>
            Cancel
          </Button>
        </DialogClose>
        <Button type="submit" variant="destructive" disabled={!confirmed || remove.isPending}>
          {remove.isPending ? <Spinner /> : null}
          Delete my account forever
        </Button>
      </DialogFooter>
    </form>
  );
}
