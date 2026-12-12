import { ListRow, ListSection } from "@/components/list-section";
import { RecurringRow } from "@/components/recurring-row";
import { Skeleton } from "@/components/ui/skeleton";
import { formatMoney } from "@/lib/format";
import { monthlyTotals, recurringCurrency } from "@/lib/recurring";
import type { RecurringSeries } from "@/lib/types/api";

function monthlyFooter(items: RecurringSeries[]): string {
  return monthlyTotals(items)
    .map((total) => `About ${formatMoney(total.amount, recurringCurrency(total))} a month`)
    .join(" · ");
}

interface RecurringGroupProps {
  title: string;
  items: RecurringSeries[];
  lapsed?: boolean;
  showMonthly?: boolean;
}

export function RecurringGroup({
  title,
  items,
  lapsed = false,
  showMonthly = false,
}: RecurringGroupProps) {
  if (items.length === 0) {
    return null;
  }

  return (
    <ListSection
      header={title}
      label={title}
      footer={showMonthly ? monthlyFooter(items) : undefined}
    >
      {items.map((series) => (
        <RecurringRow
          key={`${series.direction}:${series.currency}:${series.merchant}`}
          series={series}
          lapsed={lapsed}
        />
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
