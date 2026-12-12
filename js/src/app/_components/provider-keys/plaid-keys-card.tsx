import { KeyStatusBadge } from "@/app/_components/provider-keys/key-status-badge";
import { PlaidInstructions } from "@/app/_components/provider-keys/plaid-instructions";
import {
  PlaidKeysForm,
  plaidEnvironmentLabels,
} from "@/app/_components/provider-keys/plaid-keys-form";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import type { ProviderKeys } from "@/lib/types/api";

export function PlaidKeysCard({ keys }: { keys: ProviderKeys }) {
  const { plaid } = keys;

  return (
    <Card>
      <CardHeader>
        <CardTitle>Plaid</CardTitle>
        <CardDescription>Connects fin to your banks and brokerages.</CardDescription>
        <CardAction>
          <KeyStatusBadge configured={plaid.configured}>
            {plaid.environment === null ? "Saved" : plaidEnvironmentLabels[plaid.environment]}
          </KeyStatusBadge>
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-6">
        <PlaidInstructions redirectUri={keys.plaidRedirectUri} />
        <Separator />
        <PlaidKeysForm plaid={plaid} />
      </CardContent>
    </Card>
  );
}
