import { TermsAcceptance } from "@/app/_components/terms-acceptance";
import { ConsentMessage } from "@/app/consent/_components/consent-frame";
import { ConsentView } from "@/app/consent/_components/consent-view";
import { ErrorState } from "@/components/error-state";
import { LoadingState } from "@/components/loading-state";
import { problemStatus } from "@/lib/errors";
import { useAuthorizationRequest } from "@/lib/queries/oauth";

function AuthorizationRequestLoader({ request }: { request: string }) {
  const authorization = useAuthorizationRequest(request);

  if (authorization.isPending) {
    return <LoadingState />;
  }

  if (authorization.isError) {
    if (problemStatus(authorization.error) === 404) {
      return (
        <ConsentMessage
          title="This request expired"
          description="Requests last 10 minutes and can be answered once. Start again from your app."
        />
      );
    }

    return <ErrorState error={authorization.error} onRetry={authorization.refetch} />;
  }

  return <ConsentView request={request} authorization={authorization.data} />;
}

interface ConsentRequestLoaderProps {
  request: string;
  termsAccepted: boolean;
}

export function ConsentRequestLoader({ request, termsAccepted }: ConsentRequestLoaderProps) {
  if (!termsAccepted) {
    return <TermsAcceptance />;
  }

  return <AuthorizationRequestLoader request={request} />;
}
