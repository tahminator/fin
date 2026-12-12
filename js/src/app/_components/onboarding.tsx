import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import { SignOutButton } from "@/app/_components/sign-out-button";
import { ThemeToggle } from "@/app/_components/theme-provider";
import { PageHeader } from "@/components/page-header";
import { Button } from "@/components/ui/button";
import type { ProviderKeys } from "@/lib/types/api";

interface OnboardingProps {
  keys: ProviderKeys;
  alpacaSkipped: boolean;
  onSkipAlpaca: () => void;
}

function SkipAlpaca({ skipped, onSkip }: { skipped: boolean; onSkip: () => void }) {
  if (skipped) {
    return (
      <p className="px-1 text-center type-footnote text-muted-foreground">
        Alpaca skipped. Save your Plaid keys to continue.
      </p>
    );
  }

  return (
    <div className="flex flex-col items-center gap-1">
      <Button variant="ghost" onClick={onSkip}>
        Skip Alpaca for now
      </Button>
      <p className="px-1 text-center type-footnote text-muted-foreground">
        Investment charts use your brokerage’s prices until you add Alpaca keys from the key button
        in the toolbar.
      </p>
    </div>
  );
}

export function Onboarding({ keys, alpacaSkipped, onSkipAlpaca }: OnboardingProps) {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="pt-[env(safe-area-inset-top)]">
        <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-end px-4">
          <div className="flex items-center rounded-full glass-sm">
            <ThemeToggle />
            <SignOutButton />
          </div>
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+2rem)]">
        <PageHeader title="Set up fin" />
        <p className="px-1 type-body text-muted-foreground">
          fin uses your own Plaid and Alpaca keys. Plaid is required; Alpaca adds live market prices
          to investment charts and can be added later. You can change both from the key button in
          the toolbar.
        </p>
        <PlaidKeysCard keys={keys} />
        <AlpacaKeysCard alpaca={keys.alpaca} />
        {keys.alpaca.configured ? null : (
          <SkipAlpaca skipped={alpacaSkipped} onSkip={onSkipAlpaca} />
        )}
      </main>
    </div>
  );
}
