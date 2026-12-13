import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Skeleton } from "@/components/ui/skeleton";
import { useSummary } from "@/lib/queries/summary";

export function ConnectionUsage() {
  const summary = useSummary();

  return (
    <ListSection header="Overview">
      <ListRow>
        <ListRowLabel title="Accounts" />
        {summary.isSuccess ? (
          <span className="type-headline tabular-nums">{summary.data.accountCount}</span>
        ) : (
          <Skeleton className="h-6 w-8" />
        )}
      </ListRow>
      <ListRow>
        <ListRowLabel title="Connections" />
        {summary.isSuccess ? (
          <span className="type-headline tabular-nums">
            {summary.data.connectionCount} <span className="text-muted-foreground">of 10</span>
          </span>
        ) : (
          <Skeleton className="h-6 w-16" />
        )}
      </ListRow>
    </ListSection>
  );
}
