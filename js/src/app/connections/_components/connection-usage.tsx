import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Skeleton } from "@/components/ui/skeleton";
import { connectionLimit } from "@/lib/connection-limit";
import { useSummary } from "@/lib/queries/summary";

export function ConnectionUsage() {
  const summary = useSummary();

  return (
    <ListSection
      header="Overview"
      footer={`Plaid’s Trial plan allows ${connectionLimit} banks in total. Removing a bank doesn’t free up its slot.`}
    >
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
          <span className="type-headline tabular-nums">{summary.data.connectionCount}</span>
        ) : (
          <Skeleton className="h-6 w-8" />
        )}
      </ListRow>
      <ListRow>
        <ListRowLabel title="Banks linked" />
        {summary.isSuccess ? (
          <span className="type-headline tabular-nums">
            {summary.data.connectionsLinked}{" "}
            <span className="text-muted-foreground">of {connectionLimit}</span>
          </span>
        ) : (
          <Skeleton className="h-6 w-16" />
        )}
      </ListRow>
    </ListSection>
  );
}
