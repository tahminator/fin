import { toast } from "sonner";

import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Spinner } from "@/components/ui/spinner";
import { formText } from "@/lib/form-data";
import { useSavePlaidKeys } from "@/lib/queries/provider-keys";
import type { PlaidEnvironment, PlaidKeyStatus } from "@/lib/types/api";

export const plaidEnvironmentLabels: Record<PlaidEnvironment, string> = {
  sandbox: "Sandbox",
  production: "Production",
};

const environmentHints: Record<PlaidEnvironment, string> = {
  sandbox: "Test banks",
  production: "Real banks",
};

const environments: PlaidEnvironment[] = ["sandbox", "production"];

function EnvironmentChoice({ defaultValue }: { defaultValue: PlaidEnvironment }) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-2 text-sm font-medium">Environment</legend>
      <RadioGroup name="environment" defaultValue={defaultValue} className="grid-cols-2">
        {environments.map((environment) => (
          <Label
            key={environment}
            className="items-start gap-3 rounded-xl bg-input p-3 leading-snug has-data-checked:ring-2 has-data-checked:ring-primary"
          >
            <RadioGroupItem value={environment} className="mt-0.5" />
            <span className="flex flex-col gap-0.5">
              {plaidEnvironmentLabels[environment]}
              <span className="type-footnote font-normal text-muted-foreground">
                {environmentHints[environment]}
              </span>
            </span>
          </Label>
        ))}
      </RadioGroup>
    </fieldset>
  );
}

export function PlaidKeysForm({ plaid }: { plaid: PlaidKeyStatus }) {
  const save = useSavePlaidKeys();

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        const form = new FormData(event.currentTarget);
        const environment: PlaidEnvironment =
          formText(form, "environment") === "production" ? "production" : "sandbox";
        const body = {
          environment,
          clientId: formText(form, "clientId"),
          secret: formText(form, "secret"),
        };

        save.mutate(
          { body },
          {
            onSuccess: () => {
              toast.success("Plaid keys saved");
            },
          },
        );
      }}
    >
      <EnvironmentChoice defaultValue={plaid.environment ?? "sandbox"} />
      <TextField
        label="Client ID"
        name="clientId"
        defaultValue={plaid.clientId ?? ""}
        required
        autoComplete="off"
        spellCheck={false}
      />
      <TextField
        label="Secret"
        name="secret"
        type="password"
        required
        autoComplete="off"
        hint={
          plaid.configured
            ? "Your saved secret is never shown. Enter it to change keys."
            : undefined
        }
      />
      {save.isError ? <FormError title="Couldn’t save Plaid keys" error={save.error} /> : null}
      <Button type="submit" disabled={save.isPending}>
        {save.isPending ? <Spinner /> : null}
        {save.isPending ? "Checking with Plaid…" : "Save Plaid keys"}
      </Button>
    </form>
  );
}
