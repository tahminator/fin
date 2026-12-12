import { ListRow, ListSection } from "@/components/list-section";
import { RecurringRow } from "@/components/recurring-row";
import { Skeleton } from "@/components/ui/skeleton";
import { recurringKey } from "@/lib/recurring";
import type { RecurringSeries } from "@/lib/types/api";

interface RecurringGroupProps {
  title: string;
  items: RecurringSeries[];
  now: number;
  lapsed?: boolean;
}

export function RecurringGroup({ title, items, now, lapsed = false }: RecurringGroupProps) {
  if (items.length === 0) {
    return null;
  }

  return (
    <ListSection
      header={title}
      label={title}
      footer={lapsed ? "No payment showed up within two weeks of the expected date." : undefined}
    >
      {items.map((series) => (
        <RecurringRow key={recurringKey(series)} series={series} now={now} lapsed={lapsed} />
      ))}
    </ListSection>
  );
}

function RecurringRowSkeleton() {
  return (
    <ListRow className="not-first:before:left-4">
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <Skeleton className="h-4 w-32" />
        <Skeleton className="h-3 w-24" />
      </div>
      <Skeleton className="h-4 w-16" />
    </ListRow>
  );
}

export function RecurringListSkeleton() {
  return (
    <ListSection>
      <RecurringRowSkeleton />
      <RecurringRowSkeleton />
      <RecurringRowSkeleton />
    </ListSection>
  );
}
