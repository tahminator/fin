import { Navigate } from "react-router";

import { AppShell } from "@/app/_components/app-shell";
import { Onboarding } from "@/app/_components/onboarding";
import { ErrorState } from "@/components/error-state";
import { LoadingState } from "@/components/loading-state";
import { problemStatus } from "@/lib/errors";
import { useMe } from "@/lib/queries/me";
import { useProviderKeys } from "@/lib/queries/provider-keys";

function ProviderKeysGate() {
  const keys = useProviderKeys();

  if (keys.isPending) {
    return <LoadingState />;
  }

  if (keys.isError) {
    return <ErrorState error={keys.error} onRetry={keys.refetch} />;
  }

  if (!keys.data.plaid.configured || !keys.data.alpaca.configured) {
    return <Onboarding keys={keys.data} />;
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

  return <ProviderKeysGate />;
}
