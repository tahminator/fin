import { RecurringGroup, RecurringListSkeleton } from "@/app/recurring/_components/recurring-list";
import { RecurringSummaries } from "@/app/recurring/_components/recurring-summary";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { useNow } from "@/lib/hooks/use-now";
import { useRecurring } from "@/lib/queries/recurring";
import { groupRecurring, recurringSummaries } from "@/lib/recurring";

function RecurringResults() {
  const recurring = useRecurring();
  const now = useNow();

  if (recurring.isPending) {
    return <RecurringListSkeleton />;
  }

  if (recurring.isError) {
    return <ErrorState error={recurring.error} onRetry={recurring.refetch} />;
  }

  if (recurring.data.length === 0) {
    return (
      <EmptyState
        title="Nothing recurring yet"
        description="Subscriptions, bills and paychecks show up here after three regular payments from the same place."
      />
    );
  }

  const groups = groupRecurring(recurring.data, now);

  return (
    <>
      <RecurringSummaries summaries={recurringSummaries(groups)} now={now} />
      <RecurringGroup title="Bills and subscriptions" items={groups.bills} now={now} />
      <RecurringGroup title="Income" items={groups.income} now={now} />
      <RecurringGroup title="May have stopped" items={groups.lapsed} now={now} lapsed />
    </>
  );
}

export function RecurringPage() {
  return (
    <>
      <PageHeader title="Recurring" />
      <RecurringResults />
    </>
  );
}
