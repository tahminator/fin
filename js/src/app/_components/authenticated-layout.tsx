import { Navigate } from "react-router";

import { AppShell } from "@/app/_components/app-shell";
import { Onboarding } from "@/app/_components/onboarding";
import { TermsAcceptance } from "@/app/_components/terms-acceptance";
import { ErrorState } from "@/components/error-state";
import { LoadingState } from "@/components/loading-state";
import { problemStatus } from "@/lib/errors";
import { useAlpacaSkipped } from "@/lib/hooks/use-alpaca-skipped";
import { useMe } from "@/lib/queries/me";
import { useProviderKeys } from "@/lib/queries/provider-keys";

function ProviderKeysGate({ userId }: { userId: string }) {
  const keys = useProviderKeys();
  const alpaca = useAlpacaSkipped(userId);

  if (keys.isPending) {
    return <LoadingState />;
  }

  if (keys.isError) {
    return <ErrorState error={keys.error} onRetry={keys.refetch} />;
  }

  if (!keys.data.plaid.configured || (!keys.data.alpaca.configured && !alpaca.skipped)) {
    return (
      <Onboarding keys={keys.data} alpacaSkipped={alpaca.skipped} onSkipAlpaca={alpaca.skip} />
    );
  }

  return <AppShell />;
}

export function AuthenticatedLayout() {
  const me = useMe();

  if (me.isPending) {
    return <LoadingState />;
  }

  if (me.isError) {
    if (problemStatus(me.error) === 401) {
      return <Navigate to="/login" replace />;
    }

    return <ErrorState error={me.error} onRetry={me.refetch} />;
  }

  if (!me.data.termsAccepted) {
    return <TermsAcceptance />;
  }

  return <ProviderKeysGate userId={me.data.id} />;
}
