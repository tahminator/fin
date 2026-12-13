import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { ListSkeleton, LoadingRegion, TransactionListSkeleton } from "@/components/skeletons";
import { problemStatus } from "@/lib/errors";

interface SubscriptionFallbackProps {
  error: unknown;
  onRetry: () => Promise<unknown>;
}

export function SubscriptionFallback({ error, onRetry }: SubscriptionFallbackProps) {
  if (error === null) {
    return (
      <>
        <LoadingRegion label="Loading subscription">
          <ListSkeleton rows={3} leading="none" subtitle={false} />
        </LoadingRegion>
        <TransactionListSkeleton />
      </>
    );
  }

  if (problemStatus(error) === 404) {
    return <EmptyState title="Subscription not found" />;
  }

  return <ErrorState error={error} onRetry={onRetry} />;
}
