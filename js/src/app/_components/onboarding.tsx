import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import { SignOutButton } from "@/app/_components/sign-out-button";
import { ThemeToggle } from "@/app/_components/theme-provider";
import { PageHeader } from "@/components/page-header";
import type { ProviderKeys } from "@/lib/types/api";

export function Onboarding({ keys }: { keys: ProviderKeys }) {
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
          fin uses your own Plaid and Alpaca keys. Add both to start using the app. You can change
          them later from the key button in the toolbar.
        </p>
        <PlaidKeysCard keys={keys} />
        <AlpacaKeysCard alpaca={keys.alpaca} />
      </main>
    </div>
  );
}
