import { AlpacaInstructions } from "@/app/_components/provider-keys/alpaca-instructions";
import { AlpacaKeysForm } from "@/app/_components/provider-keys/alpaca-keys-form";
import { KeyStatusBadge } from "@/app/_components/provider-keys/key-status-badge";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import type { AlpacaKeyStatus } from "@/lib/types/api";

export function AlpacaKeysCard({ alpaca }: { alpaca: AlpacaKeyStatus }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Alpaca</CardTitle>
        <CardDescription>Provides market data for investment charts.</CardDescription>
        <CardAction>
          <KeyStatusBadge configured={alpaca.configured}>Saved</KeyStatusBadge>
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-6">
        <AlpacaInstructions />
        <Separator />
        <AlpacaKeysForm alpaca={alpaca} />
      </CardContent>
    </Card>
  );
}
