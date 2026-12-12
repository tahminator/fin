import { toast } from "sonner";

import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { formText } from "@/lib/form-data";
import { useSaveAlpacaKeys } from "@/lib/queries/provider-keys";
import type { AlpacaKeyStatus } from "@/lib/types/api";

export function AlpacaKeysForm({ alpaca }: { alpaca: AlpacaKeyStatus }) {
  const save = useSaveAlpacaKeys();

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        const form = new FormData(event.currentTarget);
        const body = { keyId: formText(form, "keyId"), secretKey: formText(form, "secretKey") };

        save.mutate(
          { body },
          {
            onSuccess: () => {
              toast.success("Alpaca keys saved");
            },
          },
        );
      }}
    >
      <TextField label="Key ID" name="keyId" required autoComplete="off" spellCheck={false} />
      <TextField
        label="Secret Key"
        name="secretKey"
        type="password"
        required
        autoComplete="off"
        hint={
          alpaca.configured
            ? "Your saved keys are never shown. Enter new ones to replace them."
            : undefined
        }
      />
      {save.isError ? <FormError title="Couldn’t save Alpaca keys" error={save.error} /> : null}
      <Button type="submit" disabled={save.isPending}>
        {save.isPending ? <Spinner /> : null}
        {save.isPending ? "Checking with Alpaca…" : "Save Alpaca keys"}
      </Button>
    </form>
  );
}
