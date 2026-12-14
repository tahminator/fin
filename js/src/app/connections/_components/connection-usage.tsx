import { ConnectionLimitInfo } from "@/app/connections/_components/connection-limit-info";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Skeleton } from "@/components/ui/skeleton";
import { connectionLimit } from "@/lib/connection-limit";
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
        <div className="flex min-w-0 flex-1 items-center gap-1">
          <span className="truncate type-body">Connections</span>
          <ConnectionLimitInfo />
        </div>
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
